package app

import (
	"testing"
	"time"
)

func TestReportsChangesAndEveryMinute(t *testing.T) {
	t0 := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	off := deviceState{battery: 80}
	for name, tc := range map[string]struct {
		after   time.Duration
		current deviceState
		want    bool
	}{
		"unchanged":         {30 * time.Second, off, false},
		"a minute":          {time.Minute, off, true},
		"change on battery": {time.Second, deviceState{battery: 79}, true},
		"cable plugged":     {time.Second, deviceState{battery: 80, plugged: true}, true},
	} {
		if got := due(t0.Add(tc.after), t0, tc.current, off); got != tc.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}
