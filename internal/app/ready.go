package app

import (
	"log"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/screen"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

// A dashboard drawn ahead is shown only this long after being drawn: it is
// redrawn every minute, so an older one means something went wrong.
const readyFor = 90 * time.Second

// readyFrame is the dashboard drawn while the lock screen is up, so that a
// touch only has to show it.
type readyFrame struct {
	frame ui.Frame
	view  ui.View
	page  int
	at    time.Time
}

// unlockTimes says where the time of the last unlock went.
type unlockTimes struct {
	total  time.Duration // from the touch to the dashboard on screen
	draw   time.Duration // drawing it, 0 if it had been drawn ahead
	screen time.Duration // putting it on the panel, copy included
	copy   time.Duration // of which copying into the framebuffer
	fix    time.Duration // from the touch to the dashboard brought up to date
}

// prepare draws the dashboard ahead.
func (a *App) prepare() {
	w, h := a.disp.Size()
	start := time.Now()
	f := ui.Render(a.model(), w, h)
	a.prepareTook = time.Since(start)
	a.ready = &readyFrame{frame: f, view: a.view, page: a.page, at: start}
}

// prepareAgain keeps the clock of the dashboard drawn ahead right. The processor
// is made fast just for this: at its slowest, drawing would take seconds during
// which a touch waits.
func (a *App) prepareAgain() {
	rest := a.resting != nil && *a.resting
	if rest {
		a.setSaving(false)
	}
	a.prepare()
	if rest {
		a.setSaving(true)
	}
}

// Touches queued while the drawn-ahead dashboard was appearing are dropped, as
// they were aimed at the lock screen. It takes little to read them all.
const (
	deafAfterOpen = 250 * time.Millisecond
	// Then what changed is brought up to date, after serving any touch.
	fixDelay = 300 * time.Millisecond
)

// open shows the dashboard after the touch (or button) that unlocked it. It
// reports whether what is shown still has to be brought up to date.
func (a *App) open() (stale bool) {
	ready := a.ready
	a.ready = nil
	a.unlock = unlockTimes{}
	if ready == nil || ready.view != a.view || ready.page != a.page || time.Since(ready.at) > readyFor {
		a.render(true)
		a.unlock = unlockTimes{total: time.Since(a.lastTouch), draw: a.drawTook, screen: a.panelTook, copy: a.copyTime()}
	} else {
		a.frame = ready.frame
		if ready.frame.View >= 0 {
			a.view, a.page = ready.frame.View, ready.frame.Page
		}
		ui.MarkUpdating(a.frame)
		a.lastFlash, a.partials = time.Now(), 0
		start := time.Now()
		a.show(a.frame.Image.Rect, screen.Flash)
		a.unlock = unlockTimes{total: time.Since(a.lastTouch), screen: time.Since(start), copy: a.copyTime()}
		a.deafUntil = time.Now().Add(deafAfterOpen)
		a.unlocking, stale = a.lastTouch, true
	}
	ms := func(d time.Duration) time.Duration { return d.Round(10 * time.Millisecond) }
	log.Printf("unlocked in %v (drawing %v, screen %v of which copy %v)",
		ms(a.unlock.total), ms(a.unlock.draw), ms(a.unlock.screen), ms(a.unlock.copy))
	return stale
}

// copyTime is how long the last refresh took to copy the image, if the screen
// can tell.
func (a *App) copyTime() time.Duration {
	if d, ok := a.disp.(interface{ CopyTime() time.Duration }); ok {
		return d.CopyTime()
	}
	return 0
}
