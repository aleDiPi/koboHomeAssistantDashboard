package app

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/screen"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

// ErrRestart ends Run after a new version has been installed.
var ErrRestart = errors.New("restart into the new version")

// Updater is implemented by update.Updater.
type Updater interface {
	Check(context.Context) (version int64, newer bool, err error)
	Install(context.Context) error
	Confirm() error
	Tried(version int64) bool
}

const installLimit = 5 * time.Minute

// SetUpdater looks for a new version every interval and offers it on screen;
// with auto it also installs it by itself while nobody is using the screen.
func (a *App) SetUpdater(u Updater, every time.Duration, auto bool) {
	a.updater, a.checkEvery, a.autoUpdate = u, every, auto
	a.found = make(chan int64, 1)
}

// updateByItself installs a waiting version once the screen is locked or, where
// there is no lock screen, idle. It reports whether to restart.
func (a *App) updateByItself(now time.Time) bool {
	inUse := !a.asleep && (a.cfg.Power.Standby || now.Sub(a.lastTouch) < a.cfg.Power.Idle)
	if !a.autoUpdate || a.available == 0 || len(a.temps) > 0 || inUse || a.updater.Tried(a.available) {
		return false
	}
	if a.install() {
		return true
	}
	// Try again at the next check.
	a.available = 0
	a.render(true)
	return false
}

// checkUpdate is called regularly while awake. The download runs apart, so
// that touches are served meanwhile.
func (a *App) checkUpdate(ctx context.Context, now time.Time) {
	if a.updater == nil {
		return
	}
	if _, connected, _ := a.src.Snapshot(); !connected {
		return
	}
	if !a.confirmedVersion {
		// Reaching Home Assistant is the proof that this version works.
		a.confirmedVersion = true
		if err := a.updater.Confirm(); err != nil {
			log.Printf("update: %v", err)
		}
	}
	if now.Before(a.nextCheck) {
		return
	}
	a.nextCheck = now.Add(a.checkEvery)
	go func() {
		version, newer, err := a.updater.Check(ctx)
		if err != nil {
			log.Printf("update check: %v", err)
			return
		}
		if newer {
			log.Printf("version %d is available", version)
		} else {
			version = 0
		}
		select {
		case a.found <- version:
		default:
		}
	}()
}

// install replaces the program, showing what is going on.
func (a *App) install() bool {
	w, h := a.disp.Size()
	a.frame = ui.RenderUpdating(w, h)
	a.show(a.frame.Image.Rect, screen.Flash)
	ctx, cancel := context.WithTimeout(context.Background(), installLimit)
	defer cancel()
	if err := a.updater.Install(ctx); err != nil {
		log.Printf("update failed: %v", err)
		a.updateFailed = true
		return false
	}
	log.Print("update installed, restarting")
	return true
}
