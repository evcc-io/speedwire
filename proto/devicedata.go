package proto

import (
	"encoding/binary"
	"fmt"
)

// DeviceID identifies a device by SUSy-ID and serial number.
type DeviceID struct {
	SusyID uint16
	Serial uint32
}

// Broadcast addresses any device.
var Broadcast = DeviceID{SusyID: 0xFFFF, Serial: 0xFFFFFFFF}

func (d DeviceID) String() string {
	return fmt.Sprintf("%d:%d", d.SusyID, d.Serial)
}

// Control bytes
const (
	ControlRequest   uint8 = 0xA0
	ControlBroadcast uint8 = 0xE0
)

// Commands
const (
	CommandRead   uint8 = 0x00
	CommandWrite  uint8 = 0x0A // unverified for parameters, known from setting the device time
	CommandLogin  uint8 = 0x0C
	CommandLogout uint8 = 0x0E
)

// Objects
const (
	ObjectLogin uint16 = 0xFFFD
)

// Status codes of a response
const (
	StatusOK            uint16 = 0x00
	StatusUnknownObject uint16 = 0x14
	StatusEmpty         uint16 = 0x15
	StatusLoginRequired uint16 = 0x17
)

// DeviceData is a Net2 device data request or response.
type DeviceData struct {
	Control     uint8
	Destination DeviceID
	DstJob      uint8 // job number for destination
	Source      DeviceID
	SrcJob      uint8 // job number for source

	Status      uint16
	PacketCount uint16 // remaining packets of a response
	PacketID    uint16 // without the request flag 0x8000
	Request     bool   // packet ID flag 0x8000

	Command    uint8
	Object     uint16
	Parameters []uint32

	// Payload follows the parameters: password on login, records in responses
	Payload []byte
}

// Bytes encodes the device data without protocol ID.
func (d *DeviceData) Bytes() []byte {
	length := 28 + 4*len(d.Parameters) + len(d.Payload)
	if length%4 != 0 {
		length += 4 - length%4
	}

	b := make([]byte, length)
	b[0] = uint8(length / 4)
	b[1] = d.Control
	binary.LittleEndian.PutUint16(b[2:], d.Destination.SusyID)
	binary.LittleEndian.PutUint32(b[4:], d.Destination.Serial)
	b[9] = d.DstJob
	binary.LittleEndian.PutUint16(b[10:], d.Source.SusyID)
	binary.LittleEndian.PutUint32(b[12:], d.Source.Serial)
	b[17] = d.SrcJob
	binary.LittleEndian.PutUint16(b[18:], d.Status)
	binary.LittleEndian.PutUint16(b[20:], d.PacketCount)

	id := d.PacketID &^ 0x8000
	if d.Request {
		id |= 0x8000
	}
	binary.LittleEndian.PutUint16(b[22:], id)

	b[24] = d.Command
	b[25] = uint8(len(d.Parameters))
	binary.LittleEndian.PutUint16(b[26:], d.Object)

	i := 28
	for _, p := range d.Parameters {
		binary.LittleEndian.PutUint32(b[i:], p)
		i += 4
	}
	copy(b[i:], d.Payload)

	return b
}

// DecodeDeviceData parses device data without protocol ID.
func DecodeDeviceData(b []byte) (*DeviceData, error) {
	if len(b) < 28 {
		return nil, fmt.Errorf("device data: length %d", len(b))
	}
	if length := int(b[0]) * 4; length != len(b) {
		return nil, fmt.Errorf("device data: length %d, header says %d", len(b), length)
	}

	d := &DeviceData{
		Control:     b[1],
		Destination: DeviceID{binary.LittleEndian.Uint16(b[2:]), binary.LittleEndian.Uint32(b[4:])},
		DstJob:      b[9],
		Source:      DeviceID{binary.LittleEndian.Uint16(b[10:]), binary.LittleEndian.Uint32(b[12:])},
		SrcJob:      b[17],
		Status:      binary.LittleEndian.Uint16(b[18:]),
		PacketCount: binary.LittleEndian.Uint16(b[20:]),
		Command:     b[24],
		Object:      binary.LittleEndian.Uint16(b[26:]),
	}

	id := binary.LittleEndian.Uint16(b[22:])
	d.PacketID = id &^ 0x8000
	d.Request = id&0x8000 != 0

	n := int(b[25])
	if 28+4*n > len(b) {
		return nil, fmt.Errorf("device data: %d parameters exceed length %d", n, len(b))
	}
	d.Parameters = make([]uint32, n)
	for i := range n {
		d.Parameters[i] = binary.LittleEndian.Uint32(b[28+4*i:])
	}
	d.Payload = b[28+4*n:]

	return d, nil
}

// RecordSize returns the record length of a read response derived from the first and last record index, 0 if unknown.
func (d *DeviceData) RecordSize() int {
	if len(d.Parameters) != 2 || d.Parameters[1] < d.Parameters[0] {
		return 0
	}
	count := int(d.Parameters[1]-d.Parameters[0]) + 1
	if len(d.Payload) == 0 || len(d.Payload)%count != 0 {
		return 0
	}
	return len(d.Payload) / count
}

// Records parses the records of a read response.
func (d *DeviceData) Records() ([]Record, error) {
	size := d.RecordSize()

	var res []Record
	for b := d.Payload; len(b) > 8; {
		r, n, err := DecodeRecord(b, d.Object, size)
		if err != nil {
			return res, err
		}
		res = append(res, r)
		b = b[n:]
	}

	return res, nil
}
