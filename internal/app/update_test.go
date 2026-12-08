package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

type fakeUpdater struct {
	installs, confirms int
	err                error
	tried              bool
}

func (f *fakeUpdater) Check(context.Context) (int64, bool, error) { return 2, true, nil }
func (f *fakeUpdater) Install(context.Context) error              { f.installs++; return f.err }
func (f *fakeUpdater) Confirm() error                             { f.confirms++; return nil }
func (f *fakeUpdater) Tried(int64) bool                           { return f.tried }

func TestUpdateIsOfferedAndNeedsTwoTaps(t *testing.T) {
	for _, failure := range []error{nil, errors.New("bad signature")} {
		a, _, _ := testApp(ui.Home)
		u := &fakeUpdater{err: failure}
		a.SetUpdater(u, time.Hour, false)
		a.checkUpdate(context.Background(), time.Now())
		a.updateReady = <-a.found > 0
		a.checkUpdate(context.Background(), time.Now())
		if u.confirms != 1 {
			t.Fatalf("confirmed %d times", u.confirms)
		}
		a.render(false)
		button := find(t, a.frame, ui.Update)

		if exit, _ := a.tap(centre(button.Rect)); exit || u.installs != 0 {
			t.Fatal("installed on the first tap")
		}
		a.render(false)
		exit, _ := a.tap(centre(button.Rect))
		if u.installs != 1 || exit != (failure == nil) || a.restart != (failure == nil) {
			t.Errorf("failure %v: installs %d, exit %v, restart %v", failure, u.installs, exit, a.restart)
		}
	}
}

func TestInstallsByItselfOnlyWhenNotInUse(t *testing.T) {
	a, _, _ := testApp(ui.Home)
	u := &fakeUpdater{}
	a.SetUpdater(u, time.Hour, true)
	now := time.Now()
	a.lastTouch, a.available = now, 2
	if a.updateByItself(now) {
		t.Fatal("installed while in use")
	}
	u.tried = true
	if a.updateByItself(now.Add(time.Hour)) {
		t.Fatal("installed again a version that was rolled back")
	}
	u.tried = false
	if !a.updateByItself(now.Add(time.Hour)) || u.installs != 1 {
		t.Fatal("not installed")
	}
}

func TestLooksOnUnlockAndInstallsAtTheNextLock(t *testing.T) {
	a, _, _ := testApp(ui.Home)
	a.cfg.Power.Standby = true
	a.SetUpdater(&fakeUpdater{}, time.Hour, true)
	now := time.Now()
	a.nextCheck, a.asleep = now.Add(time.Hour), true
	a.userWake(now)
	if a.nextCheck.After(now) {
		t.Fatal("did not look on unlock")
	}
	a.available = 2
	if a.updateByItself(now.Add(time.Hour)) {
		t.Fatal("installed before the lock screen")
	}
	a.asleep = true
	if !a.updateByItself(now) {
		t.Fatal("not installed at the lock")
	}
}
