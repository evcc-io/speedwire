package speedwire

import (
	"context"
	"encoding/binary"
	"io"
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/evcc-io/speedwire/catalog"
	"github.com/evcc-io/speedwire/proto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeDevice holds PCC.WMax and PCC.WMaxMod
type fakeDevice struct {
	mu       sync.Mutex
	value    uint32
	min, max uint32
	mode     uint32
	silent   bool   // do not answer writes
	status   uint16 // reject writes
	ignore   bool   // confirm writes without effect
	writes   []*proto.DeviceData
}

func record(lri uint16, typ uint8, words ...uint32) []byte {
	b := binary.LittleEndian.AppendUint32(nil, uint32(typ)<<24|uint32(lri)<<8|1)
	b = binary.LittleEndian.AppendUint32(b, 1700000000)
	for _, w := range words {
		b = binary.LittleEndian.AppendUint32(b, w)
	}
	return append(b, make([]byte, paramSize-len(b))...)
}

func (f *fakeDevice) handle(p *proto.Packet) []*proto.Packet {
	f.mu.Lock()
	defer f.mu.Unlock()

	d := p.DeviceData
	switch {
	case d.Command == proto.CommandWrite:
		f.writes = append(f.writes, d)
		if f.status == 0 && !f.ignore {
			f.value = binary.LittleEndian.Uint32(d.Payload[24:])
		}
		if f.silent {
			return nil
		}
		return []*proto.Packet{respond(d, f.status, 0, nil)}
	case d.Parameters[0]>>8 == 0x92D7:
		return []*proto.Packet{respond(d, 0, 0, record(0x92D7, 0, f.min, f.min, f.max, f.max, f.value, f.value), 0, 0)}
	case d.Parameters[0]>>8 == 0x92D6:
		tags := []uint32{303, 2137, 0xFFFFFE}
		for i := range tags {
			if tags[i] == f.mode {
				tags[i] |= 1 << 24
			}
		}
		return []*proto.Packet{respond(d, 0, 0, record(0x92D6, proto.TypeTags, tags...), 0, 0)}
	}
	return []*proto.Packet{respond(d, proto.StatusEmpty, 0, nil)}
}

func (f *fakeDevice) set(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// sent returns the write requests received so far
func (f *fakeDevice) sent() []*proto.DeviceData {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.writes)
}

func newFake(t *testing.T) (*fakeDevice, *Client, catalog.Datapoint) {
	t.Helper()
	f := &fakeDevice{value: 1500, max: 50000, mode: 303}
	conn, peer := testConn(t, io.Discard)
	serve(peer, f.handle)
	d, ok := catalog.ByName("PCC.WMax")
	require.True(t, ok)
	return f, testClient(conn, peer), d
}

func TestWrite(t *testing.T) {
	f, c, d := newFake(t)

	w, err := c.PrepareWrite(t.Context(), d, 1501)
	require.NoError(t, err)
	assert.Equal(t, int64(1500), w.Before.Value)
	assert.Empty(t, f.sent(), "prepare must not write")

	res, err := w.Execute(t.Context())
	require.NoError(t, err)
	assert.True(t, res.Answered)
	assert.Equal(t, int64(1501), res.After.Value)

	sent := f.sent()
	require.Len(t, sent, 1)
	req := sent[0]
	assert.Len(t, req.Bytes(), 72)
	assert.Equal(t, uint8(0xE0), req.Control)
	assert.Equal(t, uint16(0x5800), req.Object)
	assert.Equal(t, []uint32{10}, req.Parameters)
	assert.Equal(t, uint32(0x0292D701), binary.LittleEndian.Uint32(req.Payload))
	for i, v := range []uint32{0, 0, 50000, 50000, 1501, 1501, 0, 0} {
		assert.Equal(t, v, binary.LittleEndian.Uint32(req.Payload[8+4*i:]), "word %d", i)
	}
}

func TestPrepareWriteRefuses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value float64
		setup func(*fakeDevice)
	}{
		{"above limit", 50001, func(*fakeDevice) {}},
		{"below limit", -1, func(*fakeDevice) {}},
		{"fraction", 10.5, func(*fakeDevice) {}},
		{"nan", math.NaN(), func(*fakeDevice) {}},
		{"infinite", math.Inf(1), func(*fakeDevice) {}},
		{"in effect", 1501, func(f *fakeDevice) { f.mode = 2137 }},
		{"not adjustable", 1500, func(f *fakeDevice) { f.min, f.max = 1500, 1500 }},
		{"no current value", 1500, func(f *fakeDevice) { f.value = 0xFFFFFFFF }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, c, d := newFake(t)
			f.set(func() { tc.setup(f) })
			_, err := c.PrepareWrite(t.Context(), d, tc.value)
			assert.Error(t, err)
			assert.Empty(t, f.sent())
		})
	}
}

func TestOnlyReleasedParametersAreWritable(t *testing.T) {
	_, c, _ := newFake(t)
	n := 0
	for _, d := range catalog.All() {
		if d.Group == 0x6800 && d.LRI == 0x92D7 {
			n++
			continue
		}
		_, err := c.PrepareWrite(t.Context(), d, 1)
		require.ErrorIs(t, err, ErrNotWritable, d.Name)
	}
	assert.Equal(t, 1, n)
}

func TestExecuteStopsOnChange(t *testing.T) {
	for name, change := range map[string]func(*fakeDevice){
		"value": func(f *fakeDevice) { f.value = 7 },
		"mode":  func(f *fakeDevice) { f.mode = 2137 },
	} {
		t.Run(name, func(t *testing.T) {
			f, c, d := newFake(t)
			w, err := c.PrepareWrite(t.Context(), d, 1501)
			require.NoError(t, err)
			f.set(func() { change(f) })
			_, err = w.Execute(t.Context())
			assert.Error(t, err)
			assert.Empty(t, f.sent())
		})
	}

	f, c, d := newFake(t)
	w, err := c.PrepareWrite(t.Context(), d, 1501)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = w.Execute(ctx)
	assert.Error(t, err)
	assert.Empty(t, f.sent())
}

func TestExecuteWithoutResponse(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value float64
		err   error
	}{
		{"changed", 1501, nil},
		{"same value", 1500, ErrNotConfirmed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, c, d := newFake(t)
			f.set(func() { f.silent = true })
			w, err := c.PrepareWrite(t.Context(), d, tc.value)
			require.NoError(t, err)
			res, err := w.Execute(t.Context())
			require.ErrorIs(t, err, tc.err)
			assert.False(t, res.Answered)
			assert.Equal(t, int64(tc.value), res.After.Value)
			assert.Len(t, f.sent(), 1)
		})
	}
}

func TestExecuteNotConfirmed(t *testing.T) {
	for _, tc := range []struct {
		name     string
		setup    func(*fakeDevice)
		answered bool
		after    int64
	}{
		{"rejected", func(f *fakeDevice) { f.status = proto.StatusLoginRequired }, true, 1500},
		{"without effect", func(f *fakeDevice) { f.ignore = true }, true, 1500},
		{"no response, without effect", func(f *fakeDevice) { f.silent, f.ignore = true, true }, false, 1500},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f, c, d := newFake(t)
			f.set(func() { tc.setup(f) })
			w, err := c.PrepareWrite(t.Context(), d, 1501)
			require.NoError(t, err)
			res, err := w.Execute(t.Context())
			require.ErrorIs(t, err, ErrNotConfirmed)
			assert.Equal(t, tc.answered, res.Answered)
			assert.Equal(t, tc.after, res.After.Value)
			assert.Len(t, f.sent(), 1, "must not be repeated")
		})
	}
}
