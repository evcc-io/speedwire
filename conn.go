// Package speedwire talks to SMA devices via Speedwire (SMA Data2+, UDP 9522).
package speedwire

import (
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"slices"
	"sync"

	"github.com/evcc-io/speedwire/proto"
)

// Conn is a Speedwire socket bound to the multicast group. It is shared by all clients,
// discovery and energy meter listeners of a network interface.
type Conn struct {
	socket *net.UDPConn
	group  *net.UDPAddr
	log    *log.Logger

	mu        sync.RWMutex
	waiters   map[uint16]waiter // open requests by packet ID
	listeners []chan Datagram
	meters    map[string]proto.DeviceID // energy meters by source IP
}

// waiter receives the response packets of a request.
type waiter struct {
	ip net.IP
	ch chan *proto.DeviceData
}

// Datagram is a received packet with its source.
type Datagram struct {
	Source  net.IP
	Packet  *proto.Packet
	Payload []byte
}

// Option configures a Conn.
type Option func(*Conn)

// WithLogger logs sent and received packets. Login passwords are redacted.
func WithLogger(l *log.Logger) Option {
	return func(c *Conn) { c.log = l }
}

// Listen joins the Speedwire multicast group on the given interface (all if empty).
func Listen(iface string, opts ...Option) (*Conn, error) {
	group := &net.UDPAddr{IP: net.ParseIP(proto.MulticastAddress), Port: proto.Port}

	var ifi *net.Interface
	if iface != "" {
		var err error
		if ifi, err = net.InterfaceByName(iface); err != nil {
			return nil, err
		}
	}

	socket, err := net.ListenMulticastUDP("udp4", ifi, group)
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}

	c := &Conn{
		socket:  socket,
		group:   group,
		log:     log.New(io.Discard, "", 0),
		waiters: make(map[uint16]waiter),
		meters:  make(map[string]proto.DeviceID),
	}
	for _, o := range opts {
		o(c)
	}

	go c.receive()

	return c, nil
}

// Close stops receiving and closes the socket.
func (c *Conn) Close() error {
	return c.socket.Close()
}

func (c *Conn) receive() {
	b := make([]byte, 2048)
	for {
		n, src, err := c.socket.ReadFromUDP(b)
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			c.log.Printf("read: %v", err)
			continue
		}

		payload := slices.Clone(b[:n])
		p, err := proto.Decode(payload)
		if err != nil {
			c.log.Printf("recv %s: %v", src.IP, err)
			continue
		}
		c.logPacket("recv", src.IP, p, payload)

		c.dispatch(Datagram{Source: src.IP, Packet: p, Payload: payload})
	}
}

// logPacket logs the raw packet. Login packets hold the password in reversible encoding.
func (c *Conn) logPacket(dir string, ip net.IP, p *proto.Packet, b []byte) {
	if d := p.DeviceData; d != nil && d.Object == proto.ObjectLogin {
		c.log.Printf("%s %s: login command %02X status %02X, redacted", dir, ip, d.Command, d.Status)
		return
	}
	c.log.Printf("%s %s: % X", dir, ip, b)
}

func (c *Conn) dispatch(d Datagram) {
	if m := d.Packet.EnergyMeter; m != nil {
		c.mu.Lock()
		c.meters[d.Source.String()] = m.ID
		c.mu.Unlock()
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	if res := d.Packet.DeviceData; isResponse(res) {
		if w, ok := c.waiters[res.PacketID]; ok && w.ip.Equal(d.Source) {
			select {
			case w.ch <- res:
			default:
				c.log.Printf("recv %s: receiver busy, dropped", d.Source)
			}
		}
	}

	for _, ch := range c.listeners {
		select {
		case ch <- d:
		default:
		}
	}
}

// Subscribe returns a channel receiving all datagrams until Unsubscribe.
func (c *Conn) Subscribe() chan Datagram {
	ch := make(chan Datagram, 16)
	c.mu.Lock()
	c.listeners = append(c.listeners, ch)
	c.mu.Unlock()
	return ch
}

// Unsubscribe stops delivery to a channel from Subscribe.
func (c *Conn) Unsubscribe(ch chan Datagram) {
	c.mu.Lock()
	c.listeners = slices.DeleteFunc(c.listeners, func(l chan Datagram) bool { return l == ch })
	c.mu.Unlock()
}

// register assigns an unused packet ID to a request and returns the channel for its responses.
func (c *Conn) register(ip net.IP, req *proto.DeviceData) <-chan *proto.DeviceData {
	ch := make(chan *proto.DeviceData, 64)

	c.mu.Lock()
	defer c.mu.Unlock()

	for {
		req.PacketID = nextPacketID()
		if _, ok := c.waiters[req.PacketID]; !ok {
			c.waiters[req.PacketID] = waiter{ip, ch}
			return ch
		}
	}
}

func (c *Conn) unregister(id uint16) {
	c.mu.Lock()
	delete(c.waiters, id)
	c.mu.Unlock()
}

// Send writes a packet to the given address.
func (c *Conn) Send(addr *net.UDPAddr, p *proto.Packet) error {
	b := p.Bytes()
	c.logPacket("send", addr.IP, p, b)
	_, err := c.socket.WriteToUDP(b, addr)
	return err
}
