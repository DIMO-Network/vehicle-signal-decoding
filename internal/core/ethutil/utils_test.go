package ethutil

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveEtherumAddressFromString(t *testing.T) {
	want := common.HexToAddress("0x7499e92A467ec968BB34d1FF83832698e093aAe9").Bytes()

	for _, in := range []string{
		"0x7499e92A467ec968BB34d1FF83832698e093aAe9", // used to panic: slice bounds out of range [2:0]
		"7499e92A467ec968BB34d1FF83832698e093aAe9",
		"0x7499e92a467ec968bb34d1ff83832698e093aae9",
	} {
		got, err := ResolveEtherumAddressFromString(in)
		require.NoError(t, err, in)
		assert.Equal(t, want, got, in)
	}

	for _, in := range []string{"", "0x", "0x1234", "nosuch", "0xZZ99e92A467ec968BB34d1FF83832698e093aAe9"} {
		_, err := ResolveEtherumAddressFromString(in)
		assert.Error(t, err, in)
	}
}
