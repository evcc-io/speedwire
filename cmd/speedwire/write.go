package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"github.com/evcc-io/speedwire"
	"github.com/evcc-io/speedwire/catalog"
	"github.com/evcc-io/speedwire/proto"
)

// write shows the change of a parameter and sends it if execute is set. All other parameters
// of the object are compared before and after.
func write(ctx context.Context, c *speedwire.Client, d catalog.Datapoint, arg string, installer, execute bool) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	value, err := parseValue(ctx, c, d, arg)
	if err != nil {
		return err
	}

	w, err := c.PrepareWrite(ctx, d, value)
	if err != nil {
		return err
	}

	old := strconv.FormatFloat(d.Scale(w.Before.Value), 'f', -1, 64)
	fmt.Println("before:", format(d.Object(), w.Before))
	fmt.Printf("change: %s -> %s %s\n", old, strconv.FormatFloat(d.Scale(w.New), 'f', -1, 64), d.Unit)

	fmt.Printf("packet: % X\n", w.Request().Bytes())

	if !execute {
		fmt.Println("dry run, nothing was sent. Use -execute to send the change")
		return nil
	}

	before, err := snapshot(ctx, c, d.Object())
	if err != nil {
		return fmt.Errorf("nothing was sent, reading all parameters: %w", err)
	}
	file, err := backup(d, before)
	if err != nil {
		return fmt.Errorf("nothing was sent, backup: %w", err)
	}
	fmt.Println("backup:", file)

	level := ""
	if installer {
		level = "-installer "
	}
	fmt.Printf("restore: write %s-host %s -execute %04X:%04X %s\n", level, c.Addr().IP, d.Object(), d.LRI, old)

	res, werr := w.Execute(ctx)
	if res.Answered {
		fmt.Printf("status: 0x%02X\n", res.Status)
	}
	if res.After.LRI != 0 {
		fmt.Println("after: ", format(d.Object(), res.After))
	}

	if err := compare(ctx, c, d, before); err != nil {
		return errors.Join(werr, fmt.Errorf("other parameters not compared: %w", err))
	}
	if werr == nil {
		fmt.Println("write confirmed")
	}

	return werr
}

// compare lists all other parameters that differ from the snapshot.
func compare(ctx context.Context, c *speedwire.Client, d catalog.Datapoint, before map[string]string) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
	defer cancel()

	after, err := snapshot(ctx, c, d.Object())
	if err != nil {
		return err
	}

	changes := diff(before, after, d.LRI)
	for _, s := range changes {
		fmt.Println("CHANGED:", s)
	}
	fmt.Printf("compared %d records, %d other changes\n", len(before), len(changes))

	return nil
}

// parseValue parses a number, "same" stands for the current value.
func parseValue(ctx context.Context, c *speedwire.Client, d catalog.Datapoint, s string) (float64, error) {
	if s != "same" {
		return strconv.ParseFloat(s, 64)
	}

	recs, err := c.ReadLRI(ctx, d.Object(), d.LRI)
	if err != nil {
		return 0, err
	}
	if len(recs) != 1 || !recs[0].Valid {
		return 0, fmt.Errorf("%s: no current value", d.Name)
	}

	return d.Scale(recs[0].Value), nil
}

// snapshot reads all known LRI blocks of an object. The record time is not kept.
func snapshot(ctx context.Context, c *speedwire.Client, object uint16) (map[string]string, error) {
	res := make(map[string]string)

	for _, block := range blocks(object) {
		recs, err := c.Read(ctx, object, uint32(block)<<16, uint32(block)<<16|0xFFFF)
		if err != nil {
			return nil, fmt.Errorf("block %02X: %w", block, err)
		}
		for _, r := range recs {
			res[fmt.Sprintf("%04X:%04X/%02X", object, r.LRI, r.Class)] = r.String()
		}
	}
	if len(res) == 0 {
		return nil, speedwire.StatusError(proto.StatusEmpty)
	}

	return res, nil
}

// blocks returns the high bytes of all LRI known for an object.
func blocks(object uint16) []uint8 {
	var res []uint8
	for _, d := range catalog.All() {
		if b := uint8(d.LRI >> 8); d.Object() == object && !slices.Contains(res, b) {
			res = append(res, b)
		}
	}
	return res
}

// diff lists the records that differ, except those of the given LRI.
func diff(before, after map[string]string, except uint16) []string {
	keys := make(map[string]struct{})
	for k := range before {
		keys[k] = struct{}{}
	}
	for k := range after {
		keys[k] = struct{}{}
	}

	var res []string
	for k := range keys {
		if before[k] != after[k] && k[5:9] != fmt.Sprintf("%04X", except) {
			res = append(res, fmt.Sprintf("%s before %q after %q", k, before[k], after[k]))
		}
	}
	slices.Sort(res)

	return res
}

// backup stores all parameters in the user's configuration folder, as they are private.
func backup(d catalog.Datapoint, records map[string]string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "speedwire")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	b, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return "", err
	}

	name := filepath.Join(dir, fmt.Sprintf("%s-%04X-%04X.json", time.Now().Format("20060102-150405.000"), d.Object(), d.LRI))
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	_, err = f.Write(b)
	if cerr := f.Close(); err == nil {
		err = cerr
	}

	return name, err
}
