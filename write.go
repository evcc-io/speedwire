package speedwire

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/evcc-io/speedwire/catalog"
	"github.com/evcc-io/speedwire/proto"
)

// Errors returned when writing
var (
	ErrNotWritable  = errors.New("parameter not released for writing")
	ErrNotConfirmed = errors.New("write not confirmed")
)

// paramSize is the record length of numeric parameters: header, min, min, max, max, value, value, 0, 0
const paramSize = 40

// writeTimeout limits the wait for the response and for the value read back
const writeTimeout = 3 * time.Second

// release describes a parameter that may be written.
type release struct {
	object, lri uint16
	// the selection parameter modeLRI must be set to modeTag, so that the value has no effect
	modeLRI uint16
	modeTag uint32
}

// released lists the parameters that may be written. It is kept to parameters without effect
// while writing is experimental.
var released = []release{
	{object: 0x5800, lri: 0x92D7, modeLRI: 0x92D6, modeTag: 303}, // PCC.WMax while PCC.WMaxMod is off
}

// PendingWrite is a checked but not yet sent change of a numeric parameter.
type PendingWrite struct {
	Datapoint catalog.Datapoint
	Before    proto.Record // current record
	New       int64        // raw value to write

	client  *Client
	release release
	raw     []byte // current record as sent by the device
}

// WriteResult is the outcome of a write.
type WriteResult struct {
	Answered bool   // the device sent a response
	Status   uint16 // status of the response
	After    proto.Record
}

// PrepareWrite reads a parameter and checks that it can be set to value, given in display
// units. It does not change anything, that is left to Execute.
//
// Experimental: confirmed for a single unsigned parameter of a Sunny Boy only. Writing may need
// a higher login than reading, the device silently ignores the change otherwise.
func (c *Client) PrepareWrite(ctx context.Context, d catalog.Datapoint, value float64) (*PendingWrite, error) {
	i := slices.IndexFunc(released, func(r release) bool { return r.object == d.Object() && r.lri == d.LRI })
	if i < 0 {
		return nil, fmt.Errorf("%s: %w", d.Name, ErrNotWritable)
	}

	if d.Factor != 0 {
		value /= d.Factor
	}
	raw := math.Round(value)
	if !(math.Abs(value-raw) < 1e-6) { // also catches NaN and Inf
		return nil, fmt.Errorf("%s: value finer than the resolution of the parameter", d.Name)
	}

	w := &PendingWrite{Datapoint: d, client: c, release: released[i]}

	var err error
	if w.Before, w.raw, err = c.readParameter(ctx, d); err != nil {
		return nil, err
	}
	if raw < float64(w.Before.Min) || raw > float64(w.Before.Max) {
		return nil, fmt.Errorf("%s: raw value %.0f outside of the device limits %d..%d", d.Name, raw, w.Before.Min, w.Before.Max)
	}
	w.New = int64(raw)

	return w, w.checkMode(ctx)
}

// readParameter returns the only record of a numeric parameter, decoded and raw.
func (c *Client) readParameter(ctx context.Context, d catalog.Datapoint) (proto.Record, []byte, error) {
	id := uint32(d.LRI) << 8

	packets, err := c.ReadPackets(ctx, d.Object(), id, id|0xFF)
	if err != nil {
		return proto.Record{}, nil, fmt.Errorf("%s: %w", d.Name, err)
	}
	if len(packets) != 1 || len(packets[0].Payload) != paramSize {
		return proto.Record{}, nil, fmt.Errorf("%s: expected a single parameter record", d.Name)
	}

	raw := packets[0].Payload
	r, _, err := proto.DecodeRecord(raw, d.Object(), paramSize)
	switch {
	case err != nil:
		return r, nil, err
	case r.LRI != d.LRI || r.Kind != proto.KindU32 || r.Kind != d.Kind || !r.Valid:
		return r, nil, fmt.Errorf("%s: unexpected record %s", d.Name, r)
	case r.Min >= r.Max:
		return r, nil, fmt.Errorf("%s: not adjustable, limits %d..%d", d.Name, r.Min, r.Max)
	}

	return r, raw, nil
}

func (w *PendingWrite) checkMode(ctx context.Context) error {
	recs, err := w.client.ReadLRI(ctx, w.release.object, w.release.modeLRI)
	if err != nil {
		return err
	}

	if len(recs) == 1 && slices.Contains(recs[0].Tags, proto.Tag{ID: w.release.modeTag, Active: true}) {
		return nil
	}

	return fmt.Errorf("%s: only released while %04X is set to %d, device reports %v", w.Datapoint.Name, w.release.modeLRI, w.release.modeTag, recs)
}

// Request returns the packet Execute sends, without the packet ID.
func (w *PendingWrite) Request() *proto.DeviceData {
	rec := bytes.Clone(w.raw)
	binary.LittleEndian.PutUint32(rec[4:], uint32(time.Now().Unix()))
	binary.LittleEndian.PutUint32(rec[24:], uint32(w.New))
	binary.LittleEndian.PutUint32(rec[28:], uint32(w.New))

	rec[3] |= 0x02 // marks a write, the device sends the type without it

	return &proto.DeviceData{
		Control:     proto.ControlBroadcast,
		Destination: w.client.id,
		DstJob:      1,
		Source:      local,
		SrcJob:      1,
		Request:     true,
		Command:     proto.CommandWrite,
		Object:      w.release.object,
		Parameters:  []uint32{uint32(len(rec) / 4)},
		Payload:     rec,
	}
}

// Execute sends the change exactly once and reads the parameter back. It fails without sending
// if the parameter was changed since PrepareWrite. Devices do not answer the write
// command, so only a changed value confirms it. ErrNotConfirmed means that the device rejected
// the change, does not report the new value or that the value was the same before.
func (w *PendingWrite) Execute(ctx context.Context) (WriteResult, error) {
	var res WriteResult

	now, _, err := w.client.readParameter(ctx, w.Datapoint)
	if err != nil {
		return res, err
	}
	if now.Value != w.Before.Value || now.Min != w.Before.Min || now.Max != w.Before.Max {
		return res, fmt.Errorf("%s: changed since it was read, now %s", w.Datapoint.Name, now)
	}
	if err := w.checkMode(ctx); err != nil {
		return res, err
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}

	// from here on the outcome must be determined even if ctx is canceled
	ctx = context.WithoutCancel(ctx)

	req := w.Request()
	ch := w.client.conn.register(w.client.addr.IP, req)
	defer w.client.conn.unregister(req.PacketID)

	if err := w.client.send(req); err != nil {
		return res, err
	}
	if d, err := receive(ctx, ch, writeTimeout); err == nil {
		res.Answered, res.Status = true, d.Status
	}

	if res.After, err = w.readBack(ctx); err != nil {
		return res, fmt.Errorf("%w: reading back: %w", ErrNotConfirmed, err)
	}

	switch {
	case res.Answered && res.Status != proto.StatusOK:
		return res, fmt.Errorf("%w: %w, device reports %s", ErrNotConfirmed, StatusError(res.Status), res.After)
	case res.After.Value != w.New || res.After.Min != w.Before.Min || res.After.Max != w.Before.Max:
		return res, fmt.Errorf("%w: device reports %s", ErrNotConfirmed, res.After)
	case !res.Answered && w.New == w.Before.Value:
		return res, fmt.Errorf("%w: no response and the value was the same before", ErrNotConfirmed)
	}

	return res, nil
}

// readBack reads the parameter until it has the new value or writeTimeout is over.
func (w *PendingWrite) readBack(ctx context.Context) (proto.Record, error) {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	var last proto.Record
	var ok bool
	for {
		r, _, err := w.client.readParameter(ctx, w.Datapoint)
		if err == nil {
			last, ok = r, true
			if r.Value == w.New {
				return r, nil
			}
		}

		select {
		case <-ctx.Done():
			if ok {
				return last, nil
			}
			return last, err
		case <-time.After(resend):
		}
	}
}
