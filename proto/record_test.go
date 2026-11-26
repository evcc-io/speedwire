package proto

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func head(class uint8, lri uint16, typ uint8) []byte {
	b := []byte{class, 0, 0, typ, 0x10, 0x20, 0x30, 0x40}
	binary.LittleEndian.PutUint16(b[1:], lri)
	return b
}

func words(b []byte, w ...uint32) []byte {
	for _, v := range w {
		b = binary.LittleEndian.AppendUint32(b, v)
	}
	return b
}

func TestDecodeRecord(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   []byte
		object uint16
		size   int
		check  func(t *testing.T, r Record)
	}{
		{"measurement u32", words(head(1, 0x263F, 0x00), 1234, 1234, 1234, 1234, 1), 0x5100, 28, func(t *testing.T, r Record) {
			assert.Equal(t, KindU32, r.Kind)
			assert.Equal(t, int64(1234), r.Value)
			assert.True(t, r.Valid)
			assert.Equal(t, uint32(0x00263F01), r.ID())
		}},
		{"measurement s32 nan", words(head(1, 0x4635, 0x40), 0x80000000, 0x80000000, 0x80000000, 0x80000000, 1), 0x5100, 0, func(t *testing.T, r Record) {
			assert.Equal(t, KindS32, r.Kind)
			assert.False(t, r.Valid)
			assert.Equal(t, 28, r.Size)
		}},
		{"measurement type bit 0x80", words(head(1, 0x4635, 0xC0), uint32(0xFFFFFF9C), 0, 0, 0, 1), 0x5100, 28, func(t *testing.T, r Record) {
			assert.Equal(t, KindS32, r.Kind)
			assert.Equal(t, int64(-100), r.Value)
		}},
		{"min max", words(head(1, 0x295A, 0x00), 10, 90, 55, 0, 1), 0x5200, 28, func(t *testing.T, r Record) {
			assert.True(t, r.HasMinMax)
			assert.Equal(t, []int64{10, 90, 55}, []int64{r.Min, r.Max, r.Value})
		}},
		{"counter", binary.LittleEndian.AppendUint64(head(1, 0x2601, 0x00), 42), 0x5400, 16, func(t *testing.T, r Record) {
			assert.Equal(t, KindU64, r.Kind)
			assert.Equal(t, int64(42), r.Value)
			assert.True(t, r.Valid)
		}},
		{"counter nan", binary.LittleEndian.AppendUint64(head(1, 0x2601, 0x00), math.MaxUint64), 0x5400, 16, func(t *testing.T, r Record) {
			assert.False(t, r.Valid)
		}},
		{"parameter", words(head(1, 0x832A, 0x00), 0, 0, 3680, 3680, 3000, 3000, 0, 0), 0x5800, 40, func(t *testing.T, r Record) {
			assert.Equal(t, KindU32, r.Kind)
			assert.Equal(t, []int64{0, 3680, 3000}, []int64{r.Min, r.Max, r.Value})
			assert.True(t, r.HasMinMax)
		}},
		{"tags", words(head(1, 0x9241, 0x08), 303, 0x01000435, 1078, 0xFFFFFD, 0xFFFFFE, 0, 0, 0), 0x5802, 40, func(t *testing.T, r Record) {
			assert.Equal(t, KindTags, r.Kind)
			assert.Equal(t, []Tag{{303, false}, {0x435, true}, {1078, false}}, r.Tags)
		}},
		{"string", append(head(7, 0x821E, 0x10), []byte("SN: 1\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")...), 0x580E, 40, func(t *testing.T, r Record) {
			assert.Equal(t, KindString, r.Kind)
			assert.Equal(t, "SN: 1", r.Text)
		}},
		{"descriptor", words(head(1, 0x4636, 0x00), 0x010000E6, 0x0F, 0xC1, 0, 18, math.Float32bits(0.1), 0), 0x5101, 36, func(t *testing.T, r Record) {
			require.Equal(t, KindDescriptor, r.Kind)
			assert.Equal(t, uint32(230), r.Descriptor.NameTag)
			assert.Equal(t, uint32(18), r.Descriptor.UnitCode)
			assert.InDelta(t, 0.1, r.Descriptor.Factor, 1e-6)
		}},
		{"descriptor without factor", words(head(1, 0x4636, 0x00), 0x010000E6, 0, 0, 0, 18, 0x4F800000, 0), 0x5101, 36, func(t *testing.T, r Record) {
			assert.Zero(t, r.Descriptor.Factor)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, n, err := DecodeRecord(tc.data, tc.object, tc.size)
			require.NoError(t, err)
			assert.Equal(t, len(tc.data), n)
			tc.check(t, r)
		})
	}
}

func TestDecodeRecordShort(t *testing.T) {
	_, _, err := DecodeRecord(make([]byte, 7), 0x5100, 0)
	assert.Error(t, err)

	_, _, err = DecodeRecord(words(head(1, 0x832A, 0x00), 0, 0), 0x5800, 40)
	assert.Error(t, err)

	_, _, err = DecodeRecord(head(1, 0x2601, 0x00), 0x5400, 16)
	assert.Error(t, err)
}

func TestDeviceDataRecords(t *testing.T) {
	param := func(lri uint16, v uint32) []byte {
		return words(head(1, lri, 0x00), 0, 0, 10000, 10000, v, v, 0, 0)
	}

	d := &DeviceData{
		Control:     0xA0,
		Destination: DeviceID{0x7D, 1},
		Source:      DeviceID{361, 2},
		PacketID:    5,
		Command:     0x01,
		Object:      0x5800,
		Parameters:  []uint32{0, 1},
		Payload:     append(param(0x832A, 3680), param(0x832B, 100)...),
	}

	res, err := DecodeDeviceData(d.Bytes())
	require.NoError(t, err)
	assert.Equal(t, d.Source, res.Source)
	assert.Equal(t, uint16(5), res.PacketID)
	assert.Equal(t, 40, res.RecordSize())

	recs, err := res.Records()
	require.NoError(t, err)
	require.Len(t, recs, 2)
	assert.Equal(t, int64(3680), recs[0].Value)
	assert.Equal(t, uint16(0x832B), recs[1].LRI)
	assert.Equal(t, int64(100), recs[1].Value)
}

func TestPacketRoundTrip(t *testing.T) {
	p := &Packet{
		Group: 1,
		DeviceData: &DeviceData{
			Control:    0xA0,
			Request:    true,
			PacketID:   0x1234,
			Object:     0x5100,
			Parameters: []uint32{0x00263F00, 0x00263FFF},
		},
	}

	res, err := Decode(p.Bytes())
	require.NoError(t, err)
	assert.Equal(t, uint32(1), res.Group)
	require.NotNil(t, res.DeviceData)
	assert.True(t, res.DeviceData.Request)
	assert.Equal(t, uint16(0x1234), res.DeviceData.PacketID)
	assert.Equal(t, p.DeviceData.Parameters, res.DeviceData.Parameters)
}

func TestEnergyMeter(t *testing.T) {
	m := &EnergyMeter{
		ID:     DeviceID{372, 3},
		Ticker: 99,
		Values: map[OBIS]uint64{0x00010400: 1500, 0x00010800: 123456789012},
	}

	p, err := Decode((&Packet{Group: 1, EnergyMeter: m}).Bytes())
	require.NoError(t, err)
	require.NotNil(t, p.EnergyMeter)
	assert.Equal(t, m.ID, p.EnergyMeter.ID)
	assert.Equal(t, m.Values, p.EnergyMeter.Values)
	assert.Equal(t, "0:1.4.0", OBIS(0x00010400).String())
}
