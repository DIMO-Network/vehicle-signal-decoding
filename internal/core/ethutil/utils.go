package ethutil

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

// ResolveEtherumAddressFromString parses a hex Ethereum address, with or without the 0x prefix, into its 20 bytes.
func ResolveEtherumAddressFromString(etherumAddress string) ([]byte, error) {
	if !common.IsHexAddress(etherumAddress) {
		return nil, fmt.Errorf("invalid ethereum address: %q", etherumAddress)
	}
	return common.HexToAddress(etherumAddress).Bytes(), nil
}
