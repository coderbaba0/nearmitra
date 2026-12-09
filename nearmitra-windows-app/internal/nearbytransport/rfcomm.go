package nearbytransport

import (
	"errors"
	"strconv"
	"strings"
)

var (
	ErrInvalidRFCOMMEndpoint = errors.New("invalid selected RFCOMM endpoint")
	ErrRFCOMMNotPaired       = errors.New("selected RFCOMM device has no cached Windows bond")
	ErrRFCOMMAmbiguousRadio  = errors.New("selected RFCOMM device matches multiple local radios")
	ErrRFCOMMUnavailable     = errors.New("selected RFCOMM transport is unavailable")
)

// RFCOMMEndpoint is an explicit route to an already OS-paired device and a
// known service channel. Neither this address nor an OS bond authenticates a
// NearMitra peer. No service lookup, discovery or implicit channel is supplied.
type RFCOMMEndpoint struct {
	Address string
	Channel uint8
}

// ValidateRFCOMMEndpoint performs no native, radio or network operation.
func ValidateRFCOMMEndpoint(endpoint RFCOMMEndpoint) error {
	if _, err := parseBluetoothAddress(endpoint.Address); err != nil || endpoint.Channel < 1 || endpoint.Channel > 30 {
		return ErrInvalidRFCOMMEndpoint
	}
	return nil
}

func parseBluetoothAddress(address string) (uint64, error) {
	if len(address) != 17 || address != strings.ToUpper(address) {
		return 0, ErrInvalidRFCOMMEndpoint
	}
	for i, char := range []byte(address) {
		if i%3 == 2 {
			if char != ':' {
				return 0, ErrInvalidRFCOMMEndpoint
			}
		} else if !(char >= '0' && char <= '9' || char >= 'A' && char <= 'F') {
			return 0, ErrInvalidRFCOMMEndpoint
		}
	}
	value, err := strconv.ParseUint(strings.ReplaceAll(address, ":", ""), 16, 48)
	if err != nil || value == 0 {
		return 0, ErrInvalidRFCOMMEndpoint
	}
	return value, nil
}
