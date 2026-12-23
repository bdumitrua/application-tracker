package settings_test

import (
	"testing"
	"time"

	"github.com/bdumitrua/application-tracker-go/internal/settings"
)

func TestACT_7_ASkippedTimeMovesForward(t *testing.T) {
	cases := map[string]struct{ zone, wall, want string }{
		"west of UTC, skipped": {"America/New_York", "2026-03-08 02:30", "2026-03-08T07:30:00Z"},
		"east of UTC, skipped": {"Europe/Berlin", "2026-03-29 02:30", "2026-03-29T01:30:00Z"},
		"after the change":     {"America/New_York", "2026-03-08 03:30", "2026-03-08T07:30:00Z"},
		"an ordinary day":      {"Asia/Tbilisi", "2026-03-08 02:30", "2026-03-07T22:30:00Z"},
	}
	for name, test := range cases {
		zone, err := time.LoadLocation(test.zone)
		if err != nil {
			t.Fatal(err)
		}
		if got := settings.Moment(test.wall, zone).UTC().Format(time.RFC3339); got != test.want {
			t.Errorf("%s: %s in %s = %s, want %s", name, test.wall, test.zone, got, test.want)
		}
	}
}
