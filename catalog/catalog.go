// Package catalog describes the known Speedwire datapoints (LRI).
package catalog

//go:generate go run ../internal/gen https://raw.githubusercontent.com/evcc-io/speedwire-scan/main/lri/lri.json catalog_gen.go

import (
	"github.com/evcc-io/speedwire/proto"
)

// Level is the lowest login with which a datapoint was read.
type Level uint8

const (
	LevelUnknown   Level = iota
	LevelNone            // readable without login
	LevelUser            // user login
	LevelInstaller       // installer login
)

func (l Level) String() string {
	return [...]string{"unknown", "none", "user", "installer"}[l]
}

// Datapoint is an LRI within a group.
type Datapoint struct {
	Group  uint16 // group as in the web UI export, e.g. 0x6800
	LRI    uint16
	Name   string // SMA channel name, e.g. Inverter.WLim
	Kind   proto.Kind
	Unit   string
	Factor float64  // raw value × factor = display value, 0 if unknown
	Tags   []uint32 // possible selection tags
	Level  Level
}

// Object returns the request object, e.g. 0x5800 for group 0x6800.
func (d Datapoint) Object() uint16 {
	if d.Group == 0x5200 {
		return d.Group
	}
	return d.Group - 0x1000
}

// Scale converts a raw record value to the display value.
func (d Datapoint) Scale(raw int64) float64 {
	if d.Factor == 0 {
		return float64(raw)
	}
	return float64(raw) * d.Factor
}

var (
	byLRI  map[uint32]*Datapoint
	byName map[string]*Datapoint
)

func init() {
	byLRI = make(map[uint32]*Datapoint, len(datapoints))
	byName = make(map[string]*Datapoint, len(datapoints))
	for i := range datapoints {
		d := &datapoints[i]
		byLRI[uint32(d.Group)<<16|uint32(d.LRI)] = d
		if d.Name != "" {
			if _, ok := byName[d.Name]; !ok {
				byName[d.Name] = d
			}
		}
	}
}

// All returns all known datapoints ordered by group and LRI.
func All() []Datapoint {
	return datapoints
}

// Lookup returns the datapoint of an LRI in a group.
func Lookup(group, lri uint16) (Datapoint, bool) {
	d, ok := byLRI[uint32(group)<<16|uint32(lri)]
	if !ok {
		return Datapoint{}, false
	}
	return *d, true
}

// LookupObject returns the datapoint of an LRI read with the given request object.
func LookupObject(object, lri uint16) (Datapoint, bool) {
	if object == 0x5200 {
		return Lookup(0x5200, lri)
	}
	return Lookup(object+0x1000, lri)
}

// ByName returns the datapoint with the given SMA channel name.
func ByName(name string) (Datapoint, bool) {
	d, ok := byName[name]
	if !ok {
		return Datapoint{}, false
	}
	return *d, true
}

// TagText returns the German text of a selection tag.
func TagText(tag uint32) (string, bool) {
	s, ok := tags[tag]
	return s, ok
}
