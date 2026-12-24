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

// Client is a session with a single device. Requests may run concurrently.
type Client struct {
	conn    *Conn
	addr    *net.UDPAddr
	id      proto.DeviceID
	relogin bool

	mu       sync.Mutex // session state, held while logging in
	level    Level
	password string    // empty if the client must not log in again
	login    time.Time // zero if not logged in
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithoutRelogin sends the password on Login only. Requests fail with ErrLoginRequired
// once the session has expired or if the datapoint needs a higher level.
func WithoutRelogin() ClientOption {
	return func(c *Client) { c.relogin = false }
}

// Dial resolves the device at host and queries its identity.
func Dial(ctx context.Context, conn *Conn, host string, opts ...ClientOption) (*Client, error) {
	d, err := conn.Identify(ctx, host)
	if err != nil {
		return nil, err
	}

	return newClient(conn, d, opts...), nil
}

func newClient(conn *Conn, d Device, opts ...ClientOption) *Client {
	c := &Client{conn: conn, addr: d.Addr, id: d.ID, relogin: true}
	for _, o := range opts {
		o(c)
	}

	return c
}

// Close logs out.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.login.IsZero() {
		c.logout()
	}
	c.password = ""
}

// ID returns SUSy-ID and serial number of the device.
func (c *Client) ID() proto.DeviceID {
	return c.id
}

// Addr returns the device address.
func (c *Client) Addr() *net.UDPAddr {
	return c.addr
}

// Login opens a session with the given user group. Unless disabled by WithoutRelogin, the
// client logs in again when the session expires or the device asks for it. A rejected
// password is not sent again until the next Login.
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

// session returns the time of the current login, renewing it before it expires.
func (c *Client) session(ctx context.Context) (time.Time, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.relogin && c.password != "" && !c.login.IsZero() && time.Since(c.login) > sessionTimeout*9/10 {
		if err := c.doLogin(ctx); err != nil {
			return time.Time{}, err
		}
	}

	return c.login, nil
}

// renew logs in again unless a concurrent request already did so since the given login.
// It returns false if the client must not log in.
func (c *Client) renew(ctx context.Context, login time.Time) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.relogin || c.password == "" {
		return false, nil
	}
	if !c.login.Equal(login) {
		return true, nil
	}

	return true, c.doLogin(ctx)
}

// withSession runs f and repeats it after a new login if the device asks for it.
func (c *Client) withSession(ctx context.Context, f func() error) error {
	login, err := c.session(ctx)
	if err != nil {
		return err
	}

	if err = f(); !errors.Is(err, ErrLoginRequired) {
		return err
	}

	if ok, lerr := c.renew(ctx, login); lerr != nil {
		return lerr
	} else if !ok {
		return err
	}

	return f()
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
		c.password = ""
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
	var res []*proto.DeviceData

	err := c.withSession(ctx, func() (err error) {
		res, err = c.read(ctx, object, first, last)
		return err
	})

	return res, err
}

func (c *Client) read(ctx context.Context, object uint16, first, last uint32) ([]*proto.DeviceData, error) {
	req := &proto.DeviceData{
		Command:    proto.CommandRead,
		Object:     object,
		Parameters: []uint32{first, last},
	}

	ch := c.conn.register(c.addr.IP, req)
	defer c.conn.unregister(req.PacketID)

	res, err := c.exchange(ctx, req, ch)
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
	for remaining := res.PacketCount; remaining > 0; {
		res, err := receive(ctx, ch, resend)
		if err != nil {
			return packets, fmt.Errorf("incomplete response: %w", err)
		}
		if res.PacketCount >= remaining {
			continue // duplicate, response to a resent request
		}
		packets = append(packets, res)
		remaining = res.PacketCount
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

// request sends a request and returns its first response packet.
func (c *Client) request(ctx context.Context, req *proto.DeviceData) (*proto.DeviceData, error) {
	ch := c.conn.register(c.addr.IP, req)
	defer c.conn.unregister(req.PacketID)

	return c.exchange(ctx, req, ch)
}

// exchange sends a registered request and resends it until a response arrives or ctx is done.
func (c *Client) exchange(ctx context.Context, req *proto.DeviceData, ch <-chan *proto.DeviceData) (*proto.DeviceData, error) {
	for {
		if err := c.send(req); err != nil {
			return nil, err
		}

		res, err := receive(ctx, ch, resend)
		if err == nil || ctx.Err() != nil {
			return res, err
		}
	}
}

func (c *Client) send(req *proto.DeviceData) error {
	if req.Control == 0 {
		req.Control = proto.ControlRequest
	}
	req.Destination = c.id
	req.Source = local
	req.Request = true

	return c.conn.Send(c.addr, &proto.Packet{Group: 1, DeviceData: req})
}

// receive waits for the next response packet.
func receive(ctx context.Context, ch <-chan *proto.DeviceData, timeout time.Duration) (*proto.DeviceData, error) {
	t := time.NewTimer(timeout)
	defer t.Stop()

	select {
	case <-ctx.Done():
		return nil, ErrTimeout
	case <-t.C:
		return nil, ErrTimeout
	case d := <-ch:
		return d, nil
	}
}
