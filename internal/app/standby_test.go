package app

import (
	"context"
	"image"
	"slices"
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

func TestProcessorRestsWhenAskedOrLocked(t *testing.T) {
	a, src, _ := testApp(ui.Home)
	a.cfg.Power.SavingWhen = "input_boolean.rest"
	a.batteryLevel = func() int { return 50 }
	var applied []bool
	a.setSaving = func(on bool) string { applied = append(applied, on); return "" }
	state := func(s string) {
		src.states["input_boolean.rest"] = ha.State{State: s}
		a.powerSave()
	}
	state("off") // fast
	a.asleep = true
	state("off")           // locked: rests
	a.userWake(time.Now()) // fast again at once
	state("on")            // asked to rest
	a.userWake(time.Now()) // a touch does not override that
	state("unavailable")   // fast
	a.cfg.Power.Standby = true
	state("on") // with a lock screen, only that one rests
	a.asleep = true
	state("on")
	a.userWake(time.Now()) // a touch is full speed, even while asked to rest
	if want := []bool{false, true, false, true, false, true, false}; !slices.Equal(applied, want) {
		t.Fatalf("applied %v", applied)
	}
}

// Extra touches made while the dashboard was appearing must not press anything.
func TestTouchesDuringRedrawAreDropped(t *testing.T) {
	a, src, _ := testApp(ui.Lights)
	a.render(true)
	var tile ui.Region
	for _, r := range a.frame.Regions {
		if r.Action.Kind == ui.Toggle {
			tile = r
			break
		}
	}
	states, _, _ := src.Snapshot()
	before := states[tile.Action.Entity].State
	taps := make(chan image.Point, 3)
	for range 3 {
		taps <- centre(tile.Rect)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	a.Run(ctx, taps)
	states, _, _ = src.Snapshot()
	if tile.Action.Entity == "" || states[tile.Action.Entity].State != before {
		t.Fatalf("%q went from %s to %s", tile.Action.Entity, before, states[tile.Action.Entity].State)
	}
}
