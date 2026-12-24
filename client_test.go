package speedwire

import (
	"bytes"
	"context"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcc-io/speedwire/proto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "secret"

type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

// testConn returns a Conn and a peer socket acting as device, both on loopback.
func testConn(t *testing.T, w io.Writer) (*Conn, *net.UDPConn) {
	t.Helper()

	listen := func() *net.UDPConn {
		s, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		require.NoError(t, err)
		t.Cleanup(func() { s.Close() })
		return s
	}

	peer := listen()
	c := &Conn{
		socket:  listen(),
		group:   peer.LocalAddr().(*net.UDPAddr),
		log:     log.New(w, "", 0),
		waiters: make(map[uint16]waiter),
		meters:  make(map[string]proto.DeviceID),
	}
	go c.receive()

	return c, peer
}

// serve answers each request with the packets returned by handler.
func serve(peer *net.UDPConn, handler func(*proto.Packet) []*proto.Packet) {
	go func() {
		b := make([]byte, 2048)
		for {
			n, src, err := peer.ReadFromUDP(b)
			if err != nil {
				return
			}
			p, err := proto.Decode(bytes.Clone(b[:n]))
			if err != nil {
				continue
			}
			for _, r := range handler(p) {
				_, _ = peer.WriteToUDP(r.Bytes(), src)
			}
		}
	}()
}

func respond(req *proto.DeviceData, status, remaining uint16, payload []byte, params ...uint32) *proto.Packet {
	return &proto.Packet{Group: 1, DeviceData: &proto.DeviceData{
		Destination: req.Source,
		Source:      proto.DeviceID{SusyID: 361, Serial: 42},
		Status:      status,
		PacketCount: remaining,
		PacketID:    req.PacketID,
		Request:     true,
		Command:     req.Command | 1,
		Object:      req.Object,
		Parameters:  params,
		Payload:     payload,
	}}
}

func testClient(conn *Conn, peer *net.UDPConn, opts ...ClientOption) *Client {
	return newClient(conn, Device{
		Addr: peer.LocalAddr().(*net.UDPAddr),
		ID:   proto.DeviceID{SusyID: 361, Serial: 42},
	}, opts...)
}

func broadcast() *proto.Packet {
	return &proto.Packet{Group: 1, DeviceData: &proto.DeviceData{
		Destination: proto.Broadcast,
		Source:      proto.DeviceID{SusyID: 372, Serial: 7},
		Parameters:  []uint32{0, 0},
	}}
}

func counter(lri uint8, v uint8) []byte {
	return []byte{1, lri, 0x46, 0, 0, 0, 0, 0, v, 0, 0, 0, 0, 0, 0, 0}
}

func TestClientReadLogsInAndHidesPassword(t *testing.T) {
	var buf syncBuffer
	conn, peer := testConn(t, &buf)

	var mu sync.Mutex
	var logins int
	serve(peer, func(p *proto.Packet) []*proto.Packet {
		mu.Lock()
		defer mu.Unlock()

		d := p.DeviceData
		switch {
		case d.Command == proto.CommandLogin:
			logins++
			return []*proto.Packet{respond(d, proto.StatusOK, 0, d.Payload)}
		case d.Command != proto.CommandRead:
			return nil
		case logins < 2: // session lost after the first login
			return []*proto.Packet{respond(d, proto.StatusLoginRequired, 0, nil)}
		}
		return []*proto.Packet{
			respond(d, proto.StatusOK, 1, counter(0x24, 5), 0, 0),
			respond(d, proto.StatusOK, 0, counter(0x25, 6), 1, 1),
		}
	})

	c := testClient(conn, peer)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	require.NoError(t, c.Login(ctx, LevelUser, secret))

	recs, err := c.Read(ctx, 0x5400, 0x00462400, 0x004625FF)
	require.NoError(t, err)
	require.Len(t, recs, 2)
	assert.Equal(t, int64(5), recs[0].Value)
	assert.Equal(t, uint16(0x4625), recs[1].LRI)

	out := buf.String()
	assert.Contains(t, out, "redacted")

	var enc []string
	for _, b := range []byte(secret) {
		enc = append(enc, strings.ToUpper(string("0123456789abcdef"[(b+0x88)>>4])+string("0123456789abcdef"[(b+0x88)&0xF])))
	}
	assert.NotContains(t, out, strings.Join(enc, " "))
}

func TestIdentify(t *testing.T) {
	meter := &proto.EnergyMeter{ID: proto.DeviceID{SusyID: 372, Serial: 7}}

	for _, tc := range []struct {
		name    string
		handler func(*proto.Packet) []*proto.Packet
		serial  uint32
		meter   bool
	}{
		{"inverter", func(p *proto.Packet) []*proto.Packet {
			return []*proto.Packet{broadcast(), respond(p.DeviceData, proto.StatusOK, 0, nil, 0, 0)}
		}, 42, false},
		{"home manager", func(p *proto.Packet) []*proto.Packet {
			return []*proto.Packet{broadcast(), {Group: 1, EnergyMeter: meter}}
		}, 7, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, peer := testConn(t, io.Discard)
			serve(peer, tc.handler)

			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()

			for range 2 { // second call uses the remembered energy meter
				d, err := conn.identify(ctx, peer.LocalAddr().(*net.UDPAddr))
				require.NoError(t, err)
				assert.Equal(t, tc.serial, d.ID.Serial)
				assert.Equal(t, tc.meter, d.EnergyMeter)
			}
		})
	}
}

func TestIdentifyTimeout(t *testing.T) {
	conn, peer := testConn(t, io.Discard)
	serve(peer, func(*proto.Packet) []*proto.Packet { return []*proto.Packet{broadcast()} })

	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()

	_, err := conn.identify(ctx, peer.LocalAddr().(*net.UDPAddr))
	assert.ErrorIs(t, err, ErrTimeout)
}

func TestEnergyMetersSource(t *testing.T) {
	conn, peer := testConn(t, io.Discard)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	ch := conn.EnergyMeters(ctx)

	p := &proto.Packet{Group: 1, EnergyMeter: &proto.EnergyMeter{ID: proto.DeviceID{SusyID: 372, Serial: 7}}}
	_, err := peer.WriteToUDP(p.Bytes(), conn.socket.LocalAddr().(*net.UDPAddr))
	require.NoError(t, err)

	m, ok := <-ch
	require.True(t, ok)
	assert.Equal(t, "127.0.0.1", m.Source.String())
	assert.Equal(t, uint32(7), m.ID.Serial)
}

func TestClientParallelReads(t *testing.T) {
	const n = 8
	conn, peer := testConn(t, io.Discard)

	// answers only once all requests are open, in reverse order
	open := make(map[uint16]*proto.DeviceData)
	serve(peer, func(p *proto.Packet) []*proto.Packet {
		open[p.DeviceData.PacketID] = p.DeviceData
		if len(open) < n {
			return nil
		}
		var res []*proto.Packet
		for _, d := range open {
			lri := uint8(d.Parameters[0] >> 8)
			res = append([]*proto.Packet{respond(d, proto.StatusOK, 0, counter(lri, lri), 0, 0)}, res...)
		}
		clear(open)
		return res
	})

	c := testClient(conn, peer)

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			recs, err := c.ReadLRI(ctx, 0x5400, uint16(0x4600+i))
			if assert.NoError(t, err) && assert.Len(t, recs, 1) {
				assert.Equal(t, int64(i), recs[0].Value)
			}
		})
	}
	wg.Wait()

	assert.Empty(t, conn.waiters)
}

func TestClientDuplicatePackets(t *testing.T) {
	conn, peer := testConn(t, io.Discard)
	serve(peer, func(p *proto.Packet) []*proto.Packet {
		first := respond(p.DeviceData, proto.StatusOK, 1, counter(0x24, 5), 0, 0)
		return []*proto.Packet{first, first, respond(p.DeviceData, proto.StatusOK, 0, counter(0x25, 6), 1, 1)}
	})

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	packets, err := testClient(conn, peer).ReadPackets(ctx, 0x5400, 0x00462400, 0x004625FF)
	require.NoError(t, err)
	assert.Len(t, packets, 2)
}

func TestClientRelogin(t *testing.T) {
	for _, tc := range []struct {
		name   string
		opts   []ClientOption
		reject int // number of the first rejected login
		logins int
		err    error
	}{
		{"once for parallel reads", nil, 0, 2, nil},
		{"disabled", []ClientOption{WithoutRelogin()}, 0, 1, ErrLoginRequired},
		{"rejected password not repeated", nil, 2, 2, ErrLoginRequired},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, peer := testConn(t, io.Discard)

			var mu sync.Mutex
			var logins int
			serve(peer, func(p *proto.Packet) []*proto.Packet {
				mu.Lock()
				defer mu.Unlock()

				d := p.DeviceData
				switch {
				case d.Command == proto.CommandLogin:
					logins++
					var status uint16
					if tc.reject > 0 && logins >= tc.reject {
						status = 0x100
					}
					return []*proto.Packet{respond(d, status, 0, nil)}
				case logins < 2 || tc.reject > 0:
					return []*proto.Packet{respond(d, proto.StatusLoginRequired, 0, nil)}
				}
				return []*proto.Packet{respond(d, proto.StatusOK, 0, counter(0x24, 5), 0, 0)}
			})

			c := testClient(conn, peer, tc.opts...)

			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			require.NoError(t, c.Login(ctx, LevelUser, secret))

			var wg sync.WaitGroup
			for range 4 {
				wg.Go(func() { _, _ = c.ReadLRI(ctx, 0x5400, 0x4624) })
			}
			wg.Wait()

			_, err := c.ReadLRI(ctx, 0x5400, 0x4624)
			assert.ErrorIs(t, err, tc.err)

			mu.Lock()
			defer mu.Unlock()
			assert.Equal(t, tc.logins, logins)
		})
	}
}

func TestDiscover(t *testing.T) {
	for _, tc := range []struct {
		name    string
		addrs   []net.IP
		unasked bool // device sends a packet on its own
	}{
		{"by address", []net.IP{net.IPv4(127, 0, 0, 1)}, false},
		{"by unsolicited packet", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			conn, peer := testConn(t, io.Discard)
			serve(peer, func(p *proto.Packet) []*proto.Packet {
				if p.DeviceData == nil { // discovery request
					if tc.unasked {
						return []*proto.Packet{broadcast()}
					}
					return nil
				}
				return []*proto.Packet{respond(p.DeviceData, proto.StatusOK, 0, nil, 0, 0)}
			})

			ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
			defer cancel()

			devices, err := conn.Discover(ctx, tc.addrs...)
			require.NoError(t, err)
			require.Len(t, devices, 1)
			assert.Equal(t, uint32(42), devices[0].ID.Serial)
			assert.False(t, devices[0].EnergyMeter)
		})
	}
}

func TestDiscoverFuncReportsImmediately(t *testing.T) {
	conn, peer := testConn(t, io.Discard)
	serve(peer, func(p *proto.Packet) []*proto.Packet {
		if p.DeviceData == nil {
			return nil
		}
		res := respond(p.DeviceData, proto.StatusOK, 0, nil, 0, 0)
		meter := &proto.Packet{Group: 1, EnergyMeter: &proto.EnergyMeter{ID: proto.DeviceID{SusyID: 372, Serial: 7}}}
		return []*proto.Packet{res, res, meter, meter}
	})

	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()

	var found []Device
	require.NoError(t, conn.DiscoverFunc(ctx, func(d Device) {
		if found = append(found, d); d.EnergyMeter {
			cancel() // long before the timeout
		}
	}, net.IPv4(127, 0, 0, 1)))

	require.Len(t, found, 2)
	assert.False(t, found[0].EnergyMeter)
	assert.True(t, found[1].EnergyMeter)
}
