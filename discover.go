package speedwire

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"net"
	"slices"
	"time"

	"github.com/evcc-io/speedwire/proto"
)

// Device is a device found on the network.
type Device struct {
	Addr *net.UDPAddr
	ID   proto.DeviceID

	// EnergyMeter is true for devices sending telegrams, i.e. energy meters and Home
	// Managers. Use EnergyMeters to read them and Dial for all others.
	EnergyMeter bool
}

// Telegram is an energy meter telegram with its source.
type Telegram struct {
	Source net.IP
	*proto.EnergyMeter
}

// Identify returns type and identity of the device at host.
func (c *Conn) Identify(ctx context.Context, host string) (Device, error) {
	addr, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(host, fmt.Sprint(proto.Port)))
	if err != nil {
		return Device{}, err
	}

	d, err := c.identify(ctx, addr)
	if err != nil {
		return d, fmt.Errorf("%s: %w", host, err)
	}
	return d, nil
}

func (c *Conn) identify(ctx context.Context, addr *net.UDPAddr) (Device, error) {
	ch := c.Subscribe()
	defer c.Unsubscribe(ch)

	c.mu.RLock()
	id, ok := c.meters[addr.IP.String()]
	c.mu.RUnlock()
	if ok {
		return Device{Addr: addr, ID: id, EnergyMeter: true}, nil
	}

	if err := c.ping(addr); err != nil {
		return Device{}, err
	}

	tick := time.NewTicker(resend)
	defer tick.Stop()

	for {
		select {
		case <-ctx.Done():
			return Device{}, ErrTimeout

		case <-tick.C:
			if err := c.ping(addr); err != nil {
				return Device{}, err
			}

		case d := <-ch:
			if !d.Source.Equal(addr.IP) {
				continue
			}
			if m := d.Packet.EnergyMeter; m != nil {
				return Device{Addr: addr, ID: m.ID, EnergyMeter: true}, nil
			}
			if isResponse(d.Packet.DeviceData) {
				return Device{Addr: addr, ID: d.Packet.DeviceData.Source}, nil
			}
		}
	}
}

// ping requests the identity of the device at addr.
func (c *Conn) ping(addr *net.UDPAddr) error {
	return c.Send(addr, &proto.Packet{Group: 1, DeviceData: &proto.DeviceData{
		Control:     proto.ControlRequest,
		Destination: proto.Broadcast,
		Source:      local,
		Request:     true,
		PacketID:    nextPacketID(),
		Command:     proto.CommandRead,
		Parameters:  []uint32{0, 0},
	}})
}

// Discover searches for devices until ctx is done and returns them ordered by IP.
// Inverters often do not answer the discovery request. They are also found by packets sent on
// their own, which can take minutes. Devices at the given addresses are asked directly, which
// is reliable except for energy meters.
func (c *Conn) Discover(ctx context.Context, addrs ...net.IP) ([]Device, error) {
	found := make(map[string]Device)
	if err := c.DiscoverFunc(ctx, func(d Device) { found[d.Addr.IP.String()] = d }, addrs...); err != nil {
		return nil, err
	}

	res := slices.Collect(maps.Values(found))
	slices.SortFunc(res, func(a, b Device) int {
		return bytes.Compare(a.Addr.IP.To16(), b.Addr.IP.To16())
	})

	return res, nil
}

// DiscoverFunc is like Discover but calls fn for each device as soon as it is found. fn is
// called again if a device turns out to be an energy meter.
func (c *Conn) DiscoverFunc(ctx context.Context, fn func(Device), addrs ...net.IP) error {
	ch := c.Subscribe()
	defer c.Unsubscribe(ch)

	req := &proto.Packet{Group: 0xFFFFFFFF, Discovery: true}
	if err := c.Send(c.group, req); err != nil {
		return err
	}

	tick := time.NewTicker(resend)
	defer tick.Stop()

	go c.sweep(ctx, addrs)

	pending := make(map[string]*net.UDPAddr)
	found := make(map[string]Device)

	for {
		select {
		case <-ctx.Done():
			return nil

		case <-tick.C:
			if err := c.Send(c.group, req); err != nil {
				return err
			}
			for _, addr := range pending {
				if err := c.ping(addr); err != nil {
					return err
				}
			}

		case d := <-ch:
			ip := d.Source.String()
			addr := &net.UDPAddr{IP: d.Source, Port: c.group.Port}

			switch {
			case d.Packet.EnergyMeter != nil:
				if !found[ip].EnergyMeter {
					found[ip] = Device{Addr: addr, ID: d.Packet.EnergyMeter.ID, EnergyMeter: true}
					fn(found[ip])
				}
				delete(pending, ip)

			case isResponse(d.Packet.DeviceData):
				if _, ok := found[ip]; !ok {
					found[ip] = Device{Addr: addr, ID: d.Packet.DeviceData.Source}
					fn(found[ip])
				}
				delete(pending, ip)

			// discovery response or any other packet of an unknown device, own requests excluded
			case !d.Packet.Discovery:
				_, known := found[ip]
				_, waiting := pending[ip]
				if known || waiting {
					continue
				}
				pending[ip] = addr
				if err := c.ping(addr); err != nil {
					return err
				}
			}
		}
	}
}

// sweep asks all addresses for their identity until ctx is done, repeatedly as packets may get lost.
func (c *Conn) sweep(ctx context.Context, addrs []net.IP) {
	for len(addrs) > 0 {
		for _, ip := range addrs {
			// fails for unused addresses
			_ = c.ping(&net.UDPAddr{IP: ip, Port: c.group.Port})

			select {
			case <-ctx.Done():
				return
			case <-time.After(2 * time.Millisecond): // no burst of address resolutions
			}
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

// EnergyMeters delivers the multicast telegrams of energy meters and Home Managers
// until ctx is done. The channel is closed afterwards.
func (c *Conn) EnergyMeters(ctx context.Context) <-chan Telegram {
	ch := c.Subscribe()
	out := make(chan Telegram, 4)

	go func() {
		defer close(out)
		defer c.Unsubscribe(ch)

		for {
			select {
			case <-ctx.Done():
				return
			case d := <-ch:
				if d.Packet.EnergyMeter == nil {
					continue
				}
				select {
				case out <- Telegram{Source: d.Source, EnergyMeter: d.Packet.EnergyMeter}:
				default:
				}
			}
		}
	}()

	return out
}
