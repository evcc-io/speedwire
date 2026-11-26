package proto

import (
	"encoding/binary"
	"fmt"
)

// OBIS identifies an energy meter value as channel:index.type.tariff.
type OBIS uint32

func (o OBIS) String() string {
	return fmt.Sprintf("%d:%d.%d.%d", byte(o>>24), byte(o>>16), byte(o>>8), byte(o))
}

// Type returns the measurement type: 4 actual value (32 bit), 8 counter (64 bit).
func (o OBIS) Type() uint8 {
	return byte(o >> 8)
}

// EnergyMeter is the multicast telegram of an SMA Energy Meter or Home Manager.
type EnergyMeter struct {
	ID     DeviceID
	Ticker uint32 // milliseconds, wraps around
	Values map[OBIS]uint64
}

// Bytes encodes the telegram without protocol ID.
func (m *EnergyMeter) Bytes() []byte {
	b := binary.BigEndian.AppendUint16(nil, m.ID.SusyID)
	b = binary.BigEndian.AppendUint32(b, m.ID.Serial)
	b = binary.BigEndian.AppendUint32(b, m.Ticker)
	for o, v := range m.Values {
		b = binary.BigEndian.AppendUint32(b, uint32(o))
		if o.Type() == 8 {
			b = binary.BigEndian.AppendUint64(b, v)
		} else {
			b = binary.BigEndian.AppendUint32(b, uint32(v))
		}
	}
	return b
}

// DecodeEnergyMeter parses an energy meter telegram without protocol ID.
func DecodeEnergyMeter(b []byte) (*EnergyMeter, error) {
	if len(b) < 10 {
		return nil, fmt.Errorf("energy meter: length %d", len(b))
	}

	m := &EnergyMeter{
		ID:     DeviceID{binary.BigEndian.Uint16(b), binary.BigEndian.Uint32(b[2:])},
		Ticker: binary.BigEndian.Uint32(b[6:]),
		Values: make(map[OBIS]uint64),
	}

	for i := 10; i+8 <= len(b); {
		o := OBIS(binary.BigEndian.Uint32(b[i:]))
		i += 4

		if o == 0 {
			break
		}

		if o.Type() == 8 {
			if i+8 > len(b) {
				return nil, fmt.Errorf("energy meter: counter %s truncated", o)
			}
			m.Values[o] = binary.BigEndian.Uint64(b[i:])
			i += 8
		} else {
			m.Values[o] = uint64(binary.BigEndian.Uint32(b[i:]))
			i += 4
		}
	}

	return m, nil
}
