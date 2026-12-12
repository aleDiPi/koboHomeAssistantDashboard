package app

import (
	"log"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/kobo"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

// savingEntity is the entity that, while "on", asks the processor to rest.
func (a *App) savingEntity() string {
	if id := a.src.Layout().SavingWhen; id != "" {
		return id
	}
	return a.cfg.Power.SavingWhen
}

// powerSave holds the processor at its slowest while the lock screen is up, and
// makes it fast again at the first touch, whatever the hour. The saving entity
// only matters without a lock screen. The device never sleeps and Wi-Fi stays
// up: only the processor changes pace.
func (a *App) powerSave() {
	// Without a battery this is not the device.
	if a.batteryLevel() < 0 {
		return
	}
	states, _, _ := a.src.Snapshot()
	a.saving = states[a.savingEntity()].State == "on"
	rest := a.asleep || (a.saving && !a.cfg.Power.Standby)
	if a.resting != nil && *a.resting == rest {
		return
	}
	a.resting = &rest
	log.Printf("processor resting %v: %s", rest, a.setSaving(rest))
}

// lockWhenIdle puts up the lock screen after a while without touches. The
// device stays awake, so a touch opens the dashboard.
func (a *App) lockWhenIdle(now time.Time) {
	idle := a.cfg.Power.Idle
	if d := a.src.Layout().LockAfter; d > 0 {
		idle = d
	}
	if !a.cfg.Power.Standby || a.asleep || len(a.temps) > 0 || a.armed.Kind != ui.None ||
		now.Sub(a.lastTouch) < idle {
		return
	}
	a.asleep = true
	a.pickPicture()
	a.render(false)
	a.updateLight(now)
	a.prepare()
	a.powerSave() // after drawing, which goes faster before
}

// userWake opens the dashboard, as after a touch.
func (a *App) userWake(now time.Time) {
	if a.asleep {
		a.nextCheck = time.Time{} // opening the dashboard looks for a new version
	}
	a.lastTouch, a.asleep = now, false
	a.powerSave() // first of all, so that the dashboard is drawn at full speed
	a.updateLight(now)
}

// wifiAwake undoes the radio power saving that earlier versions, or the
// system, may have left on.
func wifiAwake() {
	if kobo.Battery() < 0 {
		return
	}
	if err := kobo.WifiAwake(); err != nil {
		log.Printf("wifi: %v", err)
	}
}
