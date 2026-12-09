package resource

import (
	"testing"
	"time"
)

func TestReceiptFreshUsesBoundedLocalElapsedTime(t *testing.T) {
	at := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name          string
		now, received time.Time
		maxAge        time.Duration
		want          bool
	}{
		{"at_receipt", at, at, time.Minute, true},
		{"59_999_seconds", at.Add(59999 * time.Millisecond), at, time.Minute, true},
		{"60_seconds", at.Add(time.Minute), at, time.Minute, false},
		{"expired", at.Add(time.Hour), at, time.Minute, false},
		{"future_receipt", at, at.Add(time.Nanosecond), time.Minute, false},
		{"zero_receipt", at, time.Time{}, time.Minute, false},
		{"zero_now", time.Time{}, at, time.Minute, false},
		{"zero_max_age", at, at, 0, false},
		{"negative_max_age", at, at, -time.Second, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := ReceiptFresh(test.now, test.received, test.maxAge); got != test.want {
				t.Fatalf("ReceiptFresh=%v want=%v", got, test.want)
			}
		})
	}
}
