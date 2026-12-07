package app

import (
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

func TestLocksWhenIdleAndStaysAwake(t *testing.T) {
	a, _, _ := testApp(ui.Lights)
	a.cfg.Power.Standby = true
	now := time.Now()
	a.lastTouch = now
	a.lockWhenIdle(now)
	if a.asleep {
		t.Fatal("locked while in use")
	}
	a.lockWhenIdle(now.Add(a.cfg.Power.Idle + time.Second))
	if !a.asleep {
		t.Fatal("not locked")
	}
	if _, ok := a.frame.Hit(centre(a.frame.Image.Rect)); ok {
		t.Fatal("the lock screen has something to tap")
	}
	a.userWake(now)
	a.render(true)
	if a.asleep || a.view != ui.Lights {
		t.Fatalf("locked %v, view %v", a.asleep, a.view)
	}
}

func TestProcessorRestsOnlyWhileAsked(t *testing.T) {
	a, src, _ := testApp(ui.Home)
	a.cfg.Power.SavingWhen = "input_boolean.rest"
	a.batteryLevel = func() int { return 50 }
	var applied []bool
	a.setSaving = func(on bool) string { applied = append(applied, on); return "" }
	for _, state := range []string{"off", "on", "on", "unavailable"} {
		src.states["input_boolean.rest"] = ha.State{State: state}
		a.powerSave()
	}
	if len(applied) != 3 || applied[0] || !applied[1] || applied[2] {
		t.Fatalf("applied %v", applied)
	}
}
