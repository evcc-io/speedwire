package speedwire

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/evcc-io/speedwire/proto"
)

// Level is the login user group.
type Level uint32

const (
	LevelUser      Level = 0x07
	LevelInstaller Level = 0x0A
)

func (l Level) String() string {
	switch l {
	case LevelUser:
		return "user"
	case LevelInstaller:
		return "installer"
	}
	return fmt.Sprintf("level %d", uint32(l))
}

// Errors returned by Client
var (
	ErrLoginRequired = errors.New("login required")
	ErrLoginFailed   = errors.New("login failed")
	ErrUnknownObject = errors.New("unknown object")
	ErrTimeout       = errors.New("no response")
)

// StatusError is returned for unexpected response status codes.
type StatusError uint16

func (e StatusError) Error() string {
	return fmt.Sprintf("status 0x%02X", uint16(e))
}

// resend interval for unanswered requests
const resend = 500 * time.Millisecond

// session timeout requested on login, the client logs in again after it
const sessionTimeout = 900 * time.Second

// local identity of this process
var local = proto.DeviceID{SusyID: 0x7D, Serial: 0x3A000000 | rand.Uint32N(1<<24)}

// packetID is shared by all clients, as responses are only told apart by source IP and packet ID
var packetID atomic.Uint32

func nextPacketID() uint16 {
	return uint16(packetID.Add(1) & 0x7FFF)
}

// isResponse is false for requests of other participants, e.g. broadcasts of a Home Manager
func isResponse(d *proto.DeviceData) bool {
	return d != nil && d.Command&1 == 1 && d.Destination == local
}

// Client is a session with a single inverter or battery inverter.
type Client struct {
	conn *Conn
	addr *net.UDPAddr
	id   proto.DeviceID
	rx   chan *proto.Packet

	mu       sync.Mutex
	level    Level
	password string
	login    time.Time // zero if not logged in
}

// Dial resolves the device at host and queries its identity. Energy meters and Home
// Managers do not answer, use Conn.Identify to tell them apart.
func Dial(ctx context.Context, conn *Conn, host string) (*Client, error) {
	addr, err := net.ResolveUDPAddr("udp4", net.JoinHostPort(host, fmt.Sprint(proto.Port)))
	if err != nil {
		return nil, err
	}

	c := &Client{
		conn: conn,
		addr: addr,
		id:   proto.Broadcast,
		rx:   make(chan *proto.Packet, 8),
	}
	conn.register(addr.IP.String(), c.rx)

	res, err := c.request(ctx, &proto.DeviceData{
		Command:    proto.CommandRead,
		Parameters: []uint32{0, 0},
	})
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("%s: %w", host, err)
	}
	c.id = res.Source

	return c, nil
}

// Close logs out and releases the client.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.login.IsZero() {
		c.logout()
	}
	c.conn.unregister(c.addr.IP.String(), c.rx)
}

// ID returns SUSy-ID and serial number of the device.
func (c *Client) ID() proto.DeviceID {
	return c.id
}

// Addr returns the device address.
func (c *Client) Addr() *net.UDPAddr {
	return c.addr
}

// Login opens a session with the given user group. The client logs in again when the
// session expires or the device asks for it.
func (c *Client) Login(ctx context.Context, level Level, password string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.level, c.password = level, password
	return c.doLogin(ctx)
}

// Logout closes the session.
func (c *Client) Logout() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.logout()
	c.password = ""
}

func (c *Client) doLogin(ctx context.Context) error {
	key := byte(0x88)
	if c.level == LevelInstaller {
		key = 0xBB
	}

	pw := make([]byte, 12)
	for i := range pw {
		pw[i] = key
		if i < len(c.password) {
			pw[i] += c.password[i]
		}
	}

	res, err := c.request(ctx, &proto.DeviceData{
		DstJob:     1,
		SrcJob:     1,
		Command:    proto.CommandLogin,
		Object:     proto.ObjectLogin,
		Parameters: []uint32{uint32(c.level), uint32(sessionTimeout / time.Second), uint32(time.Now().Unix()), 0},
		Payload:    pw,
	})
	if err != nil {
		return err
	}
	if res.Status != proto.StatusOK {
		return fmt.Errorf("%w: status 0x%02X", ErrLoginFailed, res.Status)
	}

	c.login = time.Now()
	return nil
}

func (c *Client) logout() {
	c.login = time.Time{}
	_ = c.send(&proto.DeviceData{
		DstJob:     3,
		SrcJob:     3,
		Command:    proto.CommandLogout,
		Object:     proto.ObjectLogin,
		Parameters: []uint32{0xFFFFFFFF},
	})
}

// Read requests the LRI range first..last (0x00LLLLKK each) of an object and returns all records.
// An empty range returns no records and no error.
func (c *Client) Read(ctx context.Context, object uint16, first, last uint32) ([]proto.Record, error) {
	packets, err := c.ReadPackets(ctx, object, first, last)

	var recs []proto.Record
	for _, p := range packets {
		r, perr := p.Records()
		recs = append(recs, r...)
		if perr != nil {
			return recs, perr
		}
	}

	return recs, err
}

// ReadLRI requests all classes of a single LRI.
func (c *Client) ReadLRI(ctx context.Context, object, lri uint16) ([]proto.Record, error) {
	return c.Read(ctx, object, uint32(lri)<<8, uint32(lri)<<8|0xFF)
}

// ReadPackets requests the LRI range first..last and returns all response packets.
// An empty range returns no packets and no error.
func (c *Client) ReadPackets(ctx context.Context, object uint16, first, last uint32) ([]*proto.DeviceData, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.password != "" && !c.login.IsZero() && time.Since(c.login) > sessionTimeout*9/10 {
		if err := c.doLogin(ctx); err != nil {
			return nil, err
		}
	}

	res, err := c.read(ctx, object, first, last)
	if errors.Is(err, ErrLoginRequired) && c.password != "" {
		if err := c.doLogin(ctx); err != nil {
			return nil, err
		}
		res, err = c.read(ctx, object, first, last)
	}

	return res, err
}

func (c *Client) read(ctx context.Context, object uint16, first, last uint32) ([]*proto.DeviceData, error) {
	req := &proto.DeviceData{
		Command:    proto.CommandRead,
		Object:     object,
		Parameters: []uint32{first, last},
	}

	res, err := c.request(ctx, req)
	if err != nil {
		return nil, err
	}

	if err := statusError(res.Status); err != nil {
		return nil, err
	}
	if res.Status == proto.StatusEmpty {
		return nil, nil
	}

	packets := []*proto.DeviceData{res}

	// large responses are split, PacketCount counts the packets still to come
	for res.PacketCount > 0 {
		ctx, cancel := context.WithTimeout(ctx, resend)
		res, err = c.receive(ctx, req.PacketID)
		cancel()
		if err != nil {
			return packets, fmt.Errorf("incomplete response: %w", err)
		}
		packets = append(packets, res)
	}

	return packets, nil
}

func statusError(status uint16) error {
	switch status {
	case proto.StatusOK, proto.StatusEmpty:
		return nil
	case proto.StatusLoginRequired:
		return ErrLoginRequired
	case proto.StatusUnknownObject:
		return ErrUnknownObject
	}
	return StatusError(status)
}

// request sends a request and resends it until a response arrives or ctx is done.
func (c *Client) request(ctx context.Context, req *proto.DeviceData) (*proto.DeviceData, error) {
	req.PacketID = nextPacketID()

	c.drain()

	for {
		if err := c.send(req); err != nil {
			return nil, err
		}

		rctx, cancel := context.WithTimeout(ctx, resend)
		res, err := c.receive(rctx, req.PacketID)
		cancel()

		if err == nil {
			return res, nil
		}
		if ctx.Err() != nil {
			return nil, ErrTimeout
		}
	}
}

func (c *Client) send(req *proto.DeviceData) error {
	req.Control = proto.ControlRequest
	req.Destination = c.id
	req.Source = local
	req.Request = true

	return c.conn.Send(c.addr, &proto.Packet{Group: 1, DeviceData: req})
}

// receive waits for the response with the given packet ID.
func (c *Client) receive(ctx context.Context, id uint16) (*proto.DeviceData, error) {
	for {
		select {
		case <-ctx.Done():
			return nil, ErrTimeout
		case p := <-c.rx:
			d := p.DeviceData
			if !isResponse(d) || d.PacketID != id {
				continue
			}
			return d, nil
		}
	}
}

func (c *Client) drain() {
	for {
		select {
		case <-c.rx:
		default:
			return
		}
	}
}
