package app

import (
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

func TestNoFaintLightWhileAskedToRest(t *testing.T) {
	a, src, _ := testApp(ui.Home)
	a.cfg.Power.SavingWhen = "input_boolean.rest"
	a.cfg.Frontlight.NightWhenOff = []string{"light.a"}
	src.states[a.cfg.Frontlight.Sun] = ha.State{State: "below_horizon"}
	src.states["light.a"] = ha.State{State: "off"}
	now := time.Now()
	a.lastTouch = now.Add(-time.Hour)
	level := func(rest string, at time.Time) int {
		src.states["input_boolean.rest"] = ha.State{State: rest}
		a.updateLight(at)
		return a.light
	}
	night, touch := a.cfg.Frontlight.NightLevel, a.cfg.Frontlight.TouchLevel
	if got := level("off", now); got != night {
		t.Errorf("dark room: %d", got)
	}
	if got := level("on", now); got != 0 {
		t.Errorf("resting: %d", got)
	}
	a.lastTouch = now
	if got := level("on", now); got != touch {
		t.Errorf("touched while resting: %d", got)
	}
	if len(a.cfg.Frontlight.NightWhenOff) != 1 {
		t.Error("the configuration was changed")
	}
}

type offline struct{ *Demo }

func (o offline) Snapshot() (map[string]ha.State, bool, error) {
	states, _, err := o.Demo.Snapshot()
	return states, false, err
}

func TestTheTouchLightGoesOutWithoutConnection(t *testing.T) {
	a, src, _ := testApp(ui.Home)
	src.states[a.cfg.Frontlight.Sun] = ha.State{State: "below_horizon"}
	a.src = offline{src}
	now := time.Now()
	a.lastTouch = now
	a.updateLight(now)
	if a.light != a.cfg.Frontlight.TouchLevel {
		t.Fatalf("touched: %d", a.light)
	}
	a.updateLight(now.Add(a.cfg.Frontlight.TouchTime))
	if a.light != a.cfg.Frontlight.NightLevel {
		t.Errorf("later: %d", a.light)
	}
}
