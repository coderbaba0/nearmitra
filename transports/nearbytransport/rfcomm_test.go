package nearbytransport

import (
	"errors"
	"testing"
)

func TestRFCOMMSelectionIsExplicitWithoutNativeDiscovery(t *testing.T) {
	for _, channel := range []uint8{1, 7, 30} {
		if err := ValidateRFCOMMEndpoint(RFCOMMEndpoint{Address: "01:23:45:67:89:AB", Channel: channel}); err != nil {
			t.Fatal(err)
		}
	}
	for _, endpoint := range []RFCOMMEndpoint{
		{}, {"", 1}, {"00:00:00:00:00:00", 1}, {"01:23:45:67:89:ab", 1},
		{"0123456789AB", 1}, {"01-23-45-67-89-AB", 1}, {"01:23:45:67:89:AB ", 1},
		{"01:23:45:67:89:AZ", 1}, {"01:23:45:67:89:AB", 0}, {"01:23:45:67:89:AB", 31},
		{"192.168.1.2", 7}, {"COM7", 7},
	} {
		if err := ValidateRFCOMMEndpoint(endpoint); !errors.Is(err, ErrInvalidRFCOMMEndpoint) {
			t.Fatalf("invalid route selected: %+v %v", endpoint, err)
		}
	}
	if value, err := parseBluetoothAddress("01:23:45:67:89:AB"); err != nil || value != 0x0123456789AB {
		t.Fatal("Windows BTH_ADDR numeric value changed", value, err)
	}
}
