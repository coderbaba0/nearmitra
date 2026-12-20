package ui

import (
	"strings"
	"testing"
)

func TestP8HomeEntryPreservesVerifiedOriginTicketAndDefault(t *testing.T) {
	ticket := strings.Repeat("a", 64)
	got, err := P8HomeURL("http://127.0.0.1:43880/#nm_bootstrap=" + ticket)
	if err != nil || got != "http://127.0.0.1:43880/p8.html#nm_bootstrap="+ticket {
		t.Fatal("P8 entry changed its verified origin or attachment")
	}
	for _, input := range []string{"https://127.0.0.1:43880/#nm_bootstrap=" + ticket, "http://attacker.example/#nm_bootstrap=" + ticket, "http://127.0.0.1:43880/?url=bad#nm_bootstrap=" + ticket, "http://127.0.0.1:43880/#nm_bootstrap=bad", "http://127.0.0.1:43880/#other=" + ticket} {
		if _, err := P8HomeURL(input); err == nil {
			t.Fatal("untrusted attachment accepted")
		}
	}
	launcher := &AppLauncher{}
	if launcher.p8Home {
		t.Fatal("legacy default changed")
	}
	launcher.SetP8Home(true)
	if !launcher.p8Home {
		t.Fatal("explicit P8 choice was lost")
	}
}
