package proto

import (
	"encoding/binary"
	"fmt"
	"math"
	"strings"
)

// Kind is the value layout of a record.
type Kind uint8

const (
	KindUnknown    Kind = iota
	KindU32             // unsigned measurement or parameter
	KindS32             // signed measurement or parameter
	KindU64             // counter
	KindTags            // selection
	KindString          // text
	KindDescriptor      // name, unit and factor of an LRI
)

func (k Kind) String() string {
	return [...]string{"unknown", "u32", "s32", "u64", "tags", "string", "descriptor"}[k]
}

// Record types, bit 0x80 does not change the layout
const (
	TypeU32    uint8 = 0x00
	TypeS32    uint8 = 0x40
	TypeTags   uint8 = 0x08
	TypeString uint8 = 0x10
)

// Tag of a selection record.
type Tag struct {
	ID     uint32
	Active bool
}

// Descriptor of an LRI as returned by the descriptor objects (x01, x03, 580F).
type Descriptor struct {
	NameTag  uint32
	UnitCode uint32
	Factor   float32 // 0 if the device gives none
}

// Record is a single datapoint of a read response.
type Record struct {
	Class uint8
	LRI   uint16
	Type  uint8
	Time  uint32 // unix timestamp
	Kind  Kind
	Size  int // record length in bytes

	// Value is set for U32, S32 and U64 records, Valid is false for the NaN markers
	Value int64
	Valid bool

	// Min and Max are set for parameters and min/max measurements
	Min, Max   int64
	HasMinMax  bool
	Tags       []Tag
	Text       string
	Descriptor *Descriptor
}

// ID returns the LRI with class as used in requests (0x00LLLLKK).
func (r Record) ID() uint32 {
	return uint32(r.LRI)<<8 | uint32(r.Class)
}

func (r Record) String() string {
	switch r.Kind {
	case KindTags:
		var s []string
		for _, t := range r.Tags {
			if t.Active {
				s = append(s, fmt.Sprintf("*%d", t.ID))
			} else {
				s = append(s, fmt.Sprint(t.ID))
			}
		}
		return fmt.Sprintf("%04X/%02X tags [%s]", r.LRI, r.Class, strings.Join(s, " "))
	case KindString:
		return fmt.Sprintf("%04X/%02X string %q", r.LRI, r.Class, r.Text)
	case KindDescriptor:
		return fmt.Sprintf("%04X/%02X descriptor tag=%d unit=%d factor=%g", r.LRI, r.Class, r.Descriptor.NameTag, r.Descriptor.UnitCode, r.Descriptor.Factor)
	}

	v := "NaN"
	if r.Valid {
		v = fmt.Sprint(r.Value)
	}
	if r.HasMinMax {
		return fmt.Sprintf("%04X/%02X %s %s [%d..%d]", r.LRI, r.Class, r.Kind, v, r.Min, r.Max)
	}
	return fmt.Sprintf("%04X/%02X %s %s", r.LRI, r.Class, r.Kind, v)
}

// DecodeRecord parses a record of a response to the given object. size is the record
// length derived from the response, 0 if unknown. It returns the bytes consumed.
func DecodeRecord(b []byte, object uint16, size int) (Record, int, error) {
	if len(b) < 8 {
		return Record{}, 0, fmt.Errorf("record: length %d", len(b))
	}

	r := Record{
		Class: b[0],
		LRI:   binary.LittleEndian.Uint16(b[1:]),
		Type:  b[3],
		Time:  binary.LittleEndian.Uint32(b[4:]),
	}

	n := func(def int) int {
		if size > 0 {
			return size
		}
		return def
	}

	need := func(n int) error {
		if len(b) < n {
			return fmt.Errorf("record %04X: length %d, need %d", r.LRI, len(b), n)
		}
		return nil
	}

	typ := r.Type &^ 0x80
	u32 := func(i int) uint32 { return binary.LittleEndian.Uint32(b[i:]) }

	switch {
	case object&1 == 1 && n(36) == 36:
		r.Kind, r.Size = KindDescriptor, 36
		if err := need(r.Size); err != nil {
			return r, 0, err
		}
		r.Descriptor = &Descriptor{
			NameTag:  u32(8) & 0xFFFFFF,
			UnitCode: u32(24) & 0xFFFFFF,
		}
		// 2^32 marks a missing factor
		if f := math.Float32frombits(u32(28)); f != 1<<32 && !math.IsNaN(float64(f)) {
			r.Descriptor.Factor = f
		}

	case typ == TypeString:
		r.Kind, r.Size = KindString, n(40)
		if err := need(r.Size); err != nil {
			return r, 0, err
		}
		r.Text = strings.TrimRight(string(b[8:r.Size]), "\x00")

	case typ == TypeTags:
		r.Kind, r.Size = KindTags, n(40)
		for i := 8; i+4 <= min(len(b), r.Size); i += 4 {
			v := u32(i)
			if v&0xFFFFFF == 0xFFFFFE {
				break
			}
			if v&0xFFFFFF == 0xFFFFFD {
				continue
			}
			r.Tags = append(r.Tags, Tag{ID: v & 0xFFFFFF, Active: v>>24 == 1})
		}

	case object&0xFF00 == 0x5400:
		r.Kind, r.Size = KindU64, n(16)
		if err := need(16); err != nil {
			return r, 0, err
		}
		v := binary.LittleEndian.Uint64(b[8:])
		r.Value = int64(v)
		r.Valid = v != math.MaxUint64 && v != 1<<63

	case (typ == TypeU32 || typ == TypeS32) && size >= 40:
		// parameter: min, min, max, max, value, value, 0, 0
		r.Kind, r.Size = kind(typ), size
		if err := need(r.Size); err != nil {
			return r, 0, err
		}
		r.Min, _ = word(typ, u32(8))
		r.Max, _ = word(typ, u32(16))
		r.Value, r.Valid = word(typ, u32(24))
		r.HasMinMax = true

	case typ == TypeU32 || typ == TypeS32:
		// measurement: value words followed by an identifier, 0x52xx holds min, max, value
		r.Kind, r.Size = kind(typ), n(28)
		if err := need(min(r.Size, 12)); err != nil {
			return r, 0, err
		}
		if object&0xFF00 == 0x5200 && len(b) >= 20 {
			r.Min, _ = word(typ, u32(8))
			r.Max, _ = word(typ, u32(12))
			r.Value, r.Valid = word(typ, u32(16))
			r.HasMinMax = true
		} else {
			r.Value, r.Valid = word(typ, u32(8))
		}

	default:
		r.Size = n(8)
	}

	return r, min(r.Size, len(b)), nil
}

func kind(typ uint8) Kind {
	if typ == TypeS32 {
		return KindS32
	}
	return KindU32
}

// word converts a raw 32 bit word, false for the NaN markers.
func word(typ uint8, v uint32) (int64, bool) {
	if typ == TypeS32 {
		return int64(int32(v)), v != 0x80000000
	}
	return int64(v), v != 0xFFFFFFFF && v != 0xFFFFFFFE
}
