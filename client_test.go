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
		socket:    listen(),
		group:     peer.LocalAddr().(*net.UDPAddr),
		log:       log.New(w, "", 0),
		receivers: make(map[string][]chan *proto.Packet),
		meters:    make(map[string]proto.DeviceID),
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

	c := &Client{
		conn: conn,
		addr: peer.LocalAddr().(*net.UDPAddr),
		id:   proto.DeviceID{SusyID: 361, Serial: 42},
		rx:   make(chan *proto.Packet, 8),
	}
	conn.register(c.addr.IP.String(), c.rx)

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
