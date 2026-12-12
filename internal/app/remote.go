package app

import (
	"log"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
)

// How long a press of the update button in Home Assistant stays wanted, so that
// a download that failed does not restart the dashboard much later.
const forcedFor = 5 * time.Minute

// remoteUpdate looks for a new version at once when the update button has been
// pressed in Home Assistant.
func (a *App) remoteUpdate(now time.Time) {
	if a.updater == nil {
		return
	}
	states, _, _ := a.src.Snapshot()
	state, known := states[ha.UpdateButton]
	if !known || state.State == "unavailable" {
		return
	}
	pressed := state.State
	if pressed == "unknown" { // never pressed
		pressed = ""
	}
	// The first value seen is an old press, or none.
	if a.lastPress == nil {
		a.lastPress = &pressed
		return
	}
	if pressed == "" || pressed == *a.lastPress {
		return
	}
	a.lastPress = &pressed
	log.Print("update button pressed in Home Assistant")
	a.forcedUntil, a.nextCheck = now.Add(forcedFor), time.Time{}
}

// forced reports whether a version just found must be installed right away,
// even if the screen is in use.
func (a *App) forced(now time.Time) bool {
	return a.available > 0 && now.Before(a.forcedUntil)
}
