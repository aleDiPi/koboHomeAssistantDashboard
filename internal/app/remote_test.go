package app

import (
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

func TestInstallFromHomeAssistantForcesIt(t *testing.T) {
	a, src, _ := testApp(ui.Home)
	a.SetUpdater(&fakeUpdater{}, time.Hour, false)
	now := time.Now()
	a.nextCheck, a.available = now.Add(time.Hour), 2
	press := func(state string) bool {
		src.states[ha.UpdateRequest] = ha.State{State: state}
		a.remoteUpdate(now)
		return a.forced(now)
	}
	// An old press, and Home Assistant restarting, are not a request.
	for _, s := range []string{"2026-01-01T10:00:00+00:00", "unavailable", "unknown", "2026-01-01T10:00:00+00:00"} {
		if press(s) {
			t.Fatalf("forced by %q", s)
		}
	}
	if !press("2026-01-02T10:00:00+00:00") || !a.nextCheck.Before(now) {
		t.Fatal("a press did not force the update")
	}
	if a.forced(now.Add(forcedFor + time.Second)) {
		t.Fatal("still forced much later")
	}
}
