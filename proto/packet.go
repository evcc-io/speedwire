// Package proto encodes and decodes SMA Speedwire packets.
package proto

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"net"
)

// Port is the Speedwire UDP port.
const Port = 9522

// MulticastAddress is the Speedwire multicast group used for discovery and energy meters.
const MulticastAddress = "239.12.255.254"

var header = []byte{'S', 'M', 'A', 0}

// Entry tags
const (
	TagGroup     uint16 = 0x02A0
	TagNet2      uint16 = 0x0010
	TagDiscovery uint16 = 0x0020
	TagIP        uint16 = 0x0030
)

// Net2 protocol IDs
const (
	ProtocolDeviceData  uint16 = 0x6065
	ProtocolEnergyMeter uint16 = 0x6069
)

// Packet is a Speedwire datagram with its tagged entries.
type Packet struct {
	Group uint32 // 0 if absent

	// Net2 content, at most one of both is set
	DeviceData  *DeviceData
	EnergyMeter *EnergyMeter

	Discovery bool   // discovery request
	IP        net.IP // discovery response
}

// Bytes encodes the packet.
func (p *Packet) Bytes() []byte {
	var b bytes.Buffer
	b.Write(header)

	entry := func(tag uint16, data []byte) {
		_ = binary.Write(&b, binary.BigEndian, uint16(len(data)))
		_ = binary.Write(&b, binary.BigEndian, tag)
		b.Write(data)
	}

	if p.Group != 0 {
		entry(TagGroup, binary.BigEndian.AppendUint32(nil, p.Group))
	}
	if p.Discovery {
		entry(TagDiscovery, nil)
	}
	if p.IP != nil {
		entry(TagIP, p.IP.To4())
	}
	if p.DeviceData != nil {
		entry(TagNet2, append(binary.BigEndian.AppendUint16(nil, ProtocolDeviceData), p.DeviceData.Bytes()...))
	}
	if p.EnergyMeter != nil {
		entry(TagNet2, append(binary.BigEndian.AppendUint16(nil, ProtocolEnergyMeter), p.EnergyMeter.Bytes()...))
	}

	// end marker
	b.Write(make([]byte, 4))
	return b.Bytes()
}

// Decode parses a Speedwire datagram. Unknown entries and Net2 protocols are skipped.
func Decode(data []byte) (*Packet, error) {
	if len(data) < 8 || !bytes.Equal(data[:4], header) {
		return nil, errors.New("not a speedwire packet")
	}

	p := new(Packet)
	for i := 4; i+4 <= len(data); {
		length := int(binary.BigEndian.Uint16(data[i:]))
		tag := binary.BigEndian.Uint16(data[i+2:])
		i += 4

		if length == 0 && tag == 0 {
			break
		}
		if i+length > len(data) {
			return nil, fmt.Errorf("entry %04x: length %d exceeds packet", tag, length)
		}
		payload := data[i : i+length]
		i += length

		switch tag {
		case TagGroup:
			if len(payload) >= 4 {
				p.Group = binary.BigEndian.Uint32(payload)
			}
		case TagDiscovery:
			p.Discovery = true
		case TagIP:
			p.IP = net.IP(bytes.Clone(payload))
		case TagNet2:
			if len(payload) < 2 {
				return nil, errors.New("net2 entry too short")
			}
			switch binary.BigEndian.Uint16(payload) {
			case ProtocolDeviceData:
				d, err := DecodeDeviceData(payload[2:])
				if err != nil {
					return nil, err
				}
				p.DeviceData = d
			case ProtocolEnergyMeter:
				m, err := DecodeEnergyMeter(payload[2:])
				if err != nil {
					return nil, err
				}
				p.EnergyMeter = m
			}
		}
	}

	return p, nil
}
