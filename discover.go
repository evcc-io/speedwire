package speedwire

import (
	"context"
	"net"
	"time"

	"github.com/evcc-io/speedwire/proto"
)

// Discover sends discovery requests until ctx is done and returns the IPs of all devices
// that answer or send energy meter telegrams. Not all inverters answer the request.
func (c *Conn) Discover(ctx context.Context) ([]net.IP, error) {
	ch := c.Subscribe()
	defer c.Unsubscribe(ch)

	req := &proto.Packet{Group: 0xFFFFFFFF, Discovery: true}
	if err := c.Send(c.group, req); err != nil {
		return nil, err
	}

	tick := time.NewTicker(time.Second)
	defer tick.Stop()

	seen := make(map[string]bool)
	var res []net.IP

	for {
		select {
		case <-ctx.Done():
			return res, nil

		case <-tick.C:
			if err := c.Send(c.group, req); err != nil {
				return res, err
			}

		case d := <-ch:
			if d.Packet.IP == nil && d.Packet.EnergyMeter == nil || seen[d.Source.String()] {
				continue
			}
			seen[d.Source.String()] = true
			res = append(res, d.Source)
		}
	}
}

// EnergyMeters delivers the multicast telegrams of energy meters and Home Managers
// until ctx is done. The channel is closed afterwards.
func (c *Conn) EnergyMeters(ctx context.Context) <-chan *proto.EnergyMeter {
	ch := c.Subscribe()
	out := make(chan *proto.EnergyMeter, 4)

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
				case out <- d.Packet.EnergyMeter:
				default:
				}
			}
		}
	}()

	return out
}
