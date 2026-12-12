package app

import (
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/screen"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

func TestDashboardIsDrawnWhileLocked(t *testing.T) {
	a, src, disp := testApp(ui.Lights)
	a.cfg.Power.Standby = true
	now := time.Now()
	a.lastTouch = now.Add(-time.Hour)
	a.lockWhenIdle(now)
	if a.ready == nil {
		t.Fatal("nothing drawn ahead")
	}

	// A light changes while locked.
	st := src.states["light.a"]
	st.State = map[bool]string{true: "off", false: "on"}[st.State == "on"]
	src.states["light.a"] = st

	a.userWake(now)
	disp.log = nil
	if !a.open() || len(disp.log) != 1 {
		t.Fatalf("shown %v", disp.log)
	}
	a.render(false) // later, after any touch
	if len(disp.log) < 2 || disp.log[0].mode != screen.Flash {
		t.Fatalf("shown %v", disp.log)
	}
	for _, s := range disp.log[1:] {
		if s.mode != screen.Quality || s.r == disp.log[0].r {
			t.Fatalf("the change redrew %v", disp.log)
		}
	}
	if a.unlock.draw != 0 || a.unlock.fix == 0 || a.ready != nil || !a.deafUntil.After(now) {
		t.Fatalf("draw %v, deaf until %v", a.unlock.draw, a.deafUntil)
	}
}

func TestOldDrawingIsNotShown(t *testing.T) {
	a, _, disp := testApp(ui.Lights)
	a.prepare()
	a.ready.at = time.Now().Add(-time.Hour)
	disp.log = nil
	a.lastTouch = time.Now()
	a.open()
	if a.unlock.draw == 0 || len(disp.log) != 1 {
		t.Fatalf("draw %v, shown %v", a.unlock.draw, disp.log)
	}
}
