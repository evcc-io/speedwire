package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBlocks(t *testing.T) {
	res := blocks(0x5800)
	assert.Contains(t, res, uint8(0x92))
	assert.Contains(t, res, uint8(0x83))
	assert.Less(t, len(res), 40)
}

func TestDiff(t *testing.T) {
	before := map[string]string{"5800:92D7/01": "1", "5800:832A/01": "2", "5800:8343/01": "3", "5800:8344/01": "4"}
	after := map[string]string{"5800:92D7/01": "9", "5800:832A/01": "2", "5800:8343/01": "8", "5800:8345/01": "5"}

	assert.Equal(t, []string{
		`5800:8343/01 before "3" after "8"`,
		`5800:8344/01 before "4" after ""`,
		`5800:8345/01 before "" after "5"`,
	}, diff(before, after, 0x92D7))
}
