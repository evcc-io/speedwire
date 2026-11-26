package speedwire

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"time"

	"github.com/evcc-io/speedwire/catalog"
	"github.com/evcc-io/speedwire/proto"
)

// Write sets a parameter to a raw value.
//
// Experimental: the request layout is derived from the time-set command (0x0A) and
// not yet verified for parameters. Check the result by reading the parameter back.
func (c *Client) Write(ctx context.Context, object uint16, class uint8, lri uint16, typ uint8, raw uint32) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	id := uint32(lri)<<8 | uint32(class)

	rec := make([]byte, 12)
	rec[0] = class
	binary.LittleEndian.PutUint16(rec[1:], lri)
	rec[3] = typ
	binary.LittleEndian.PutUint32(rec[4:], uint32(time.Now().Unix()))
	binary.LittleEndian.PutUint32(rec[8:], raw)

	req := &proto.DeviceData{
		Command:    proto.CommandWrite,
		Object:     object,
		Parameters: []uint32{id, id},
		Payload:    rec,
	}

	res, err := c.request(ctx, req)
	if err != nil {
		return err
	}
	if res.Status == proto.StatusLoginRequired && c.password != "" {
		if err := c.doLogin(ctx); err != nil {
			return err
		}
		if res, err = c.request(ctx, req); err != nil {
			return err
		}
	}

	if res.Status == proto.StatusOK {
		return nil
	}
	if err := statusError(res.Status); err != nil {
		return err
	}
	return StatusError(res.Status)
}

// SetValue writes a numeric parameter in display units, scaled by the datapoint factor.
func (c *Client) SetValue(ctx context.Context, d catalog.Datapoint, class uint8, value float64) error {
	if d.Kind != proto.KindU32 && d.Kind != proto.KindS32 {
		return fmt.Errorf("%s: not a numeric parameter", d.Name)
	}

	if d.Factor != 0 {
		value /= d.Factor
	}
	raw := math.Round(value)

	typ := proto.TypeU32
	if d.Kind == proto.KindS32 {
		typ = proto.TypeS32
		if raw < math.MinInt32 || raw > math.MaxInt32 {
			return fmt.Errorf("%s: %g out of range", d.Name, value)
		}
		return c.Write(ctx, d.Object(), class, d.LRI, typ, uint32(int32(raw)))
	}

	if raw < 0 || raw > math.MaxUint32-2 {
		return fmt.Errorf("%s: %g out of range", d.Name, value)
	}
	return c.Write(ctx, d.Object(), class, d.LRI, typ, uint32(raw))
}

// SetTag selects a tag of a selection parameter.
func (c *Client) SetTag(ctx context.Context, d catalog.Datapoint, class uint8, tag uint32) error {
	if d.Kind != proto.KindTags {
		return fmt.Errorf("%s: not a selection parameter", d.Name)
	}
	return c.Write(ctx, d.Object(), class, d.LRI, proto.TypeTags, tag&0xFFFFFF|0x01000000)
}
