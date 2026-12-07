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

// powerSave follows that entity, at once. The device never sleeps and Wi-Fi
// stays up: only the processor changes pace. Anything but "on" means active.
func (a *App) powerSave() {
	// Without a battery this is not the device.
	if a.batteryLevel() < 0 {
		return
	}
	states, _, _ := a.src.Snapshot()
	saving := states[a.savingEntity()].State == "on"
	if a.saving != nil && *a.saving == saving {
		return
	}
	a.saving = &saving
	log.Printf("power saving %v: %s", saving, a.setSaving(saving))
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
}

// userWake opens the dashboard, as after a touch.
func (a *App) userWake(now time.Time) {
	a.lastTouch, a.asleep = now, false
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
