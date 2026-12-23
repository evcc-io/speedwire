package catalog

import (
	"testing"

	"github.com/evcc-io/speedwire/proto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLookup(t *testing.T) {
	d, ok := ByName("Inverter.WLim")
	require.True(t, ok)
	assert.Equal(t, uint16(0x6800), d.Group)
	assert.Equal(t, uint16(0x5800), d.Object())
	assert.Equal(t, LevelUser, d.Level)

	d, ok = LookupObject(0x5802, 0x9241)
	require.True(t, ok)
	assert.Equal(t, "Inverter.WModCfg.WMod", d.Name)
	assert.Equal(t, proto.KindTags, d.Kind)
	assert.Equal(t, LevelInstaller, d.Level)
	assert.NotEmpty(t, d.Tags)

	d, ok = LookupObject(0x5400, 0x463B)
	require.True(t, ok)
	assert.Equal(t, "Wh", d.Unit)
	assert.Equal(t, LevelUnknown, d.Level)

	_, ok = Lookup(0x6100, 0x0001)
	assert.False(t, ok)
}

func TestScale(t *testing.T) {
	assert.Equal(t, 1234.0, Datapoint{}.Scale(1234))
	assert.InDelta(t, 12.34, Datapoint{Factor: 0.01}.Scale(1234), 1e-9)
}

func TestTagText(t *testing.T) {
	s, ok := TagText(303)
	assert.True(t, ok)
	assert.NotEmpty(t, s)

	_, ok = TagText(0xFFFFFF)
	assert.False(t, ok)
}
