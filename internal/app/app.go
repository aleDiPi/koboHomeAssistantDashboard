// Package app connects Home Assistant, the screen and the touch panel.
package app

import (
	"bytes"
	"context"
	"errors"
	"image"
	"log"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/config"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/kobo"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/screen"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ui"
)

// Source provides entity states and runs services.
type Source interface {
	Snapshot() (map[string]ha.State, bool, error)
	Updates() <-chan struct{}
	History() map[string][]ha.Point
	Events() []ha.Event
	Forecast() []ha.Forecast
	Layout() config.Layout
	Call(domain, service, entity string, data map[string]any) error
	// Reconnect starts afresh after the device has slept.
	Reconnect()
	// Report publishes the sensors of the device.
	Report([]ha.Sensor) error
}

const (
	settleDelay   = 150 * time.Millisecond // groups bursts of state changes
	pressTime     = 600 * time.Millisecond // how long a tapped tile stays inverted
	tempDelay     = 900 * time.Millisecond // idle time before sending a temperature
	tempExpiry    = 8 * time.Second        // give up waiting for confirmation
	confirmWindow = 4 * time.Second
	maxPartials   = 60 // flash after this many partial updates, against ghosting
	// Touches queued while the whole screen was being redrawn are read right
	// after it: within this time they are dropped.
	deafAfterFlash = 600 * time.Millisecond
)

type pending struct {
	value         float64
	sendAt, until time.Time
	sent          bool
}

type App struct {
	cfg  config.Config
	src  Source
	disp screen.Display
	loc  *time.Location

	frame      ui.Frame
	view       ui.View
	page       int
	temps      map[string]*pending
	armed      ui.Action // waiting for a second touch
	armedUntil time.Time
	lastFlash  time.Time
	partials   int

	lastTouch time.Time
	deafUntil time.Time // touches before this are ignored
	// Where the time of the last full redraw went, and of the last unlock.
	drawTook, panelTook time.Duration
	unlock              unlockTimes
	ready               *readyFrame // the dashboard drawn ahead, while locked
	prepareTook         time.Duration
	unlocking           time.Time // the touch whose dashboard is not up to date yet
	rendered            time.Time
	asleep              bool // showing the lock screen
	buttons             <-chan struct{}

	batteryLevel  func() int
	plugged       func() bool
	reported      time.Time
	reportChecked time.Time
	saving        bool  // the saving entity is on
	resting       *bool // processor slowed down, nil until applied
	setSaving     func(bool) string

	updater          Updater // nil when updates are off
	checkEvery       time.Duration
	nextCheck        time.Time
	found            chan int64
	available        int64 // newer version waiting, 0 if none
	autoUpdate       bool
	version          string
	updateReady      bool
	updateFailed     bool
	lastPress        *string   // of the update button, nil until seen
	forcedUntil      time.Time // a version found before this is installed at once
	releasePages     string    // address of a release's page, without its version
	confirmedVersion bool
	restart          bool
	picture          *image.Gray // of the standby screen, nil if none
	pictures         []string
	picturePath      string
	sent             deviceState
	light            int // frontlight level in use, -1 before the first one
	battery          int
	batteryLog       time.Time
}

func New(cfg config.Config, src Source, disp screen.Display, loc *time.Location) *App {
	return &App{cfg: cfg, src: src, disp: disp, loc: loc, temps: map[string]*pending{}, light: -1, battery: -1,
		batteryLevel: kobo.Battery, plugged: kobo.Plugged, setSaving: kobo.PowerSave}
}

// SetVersion tells which program is running, to be published with the sensors.
func (a *App) SetVersion(v string) { a.version = v }

// SetReleasePages tells where releases are described: the address of one is
// this followed by its version.
func (a *App) SetReleasePages(prefix string) { a.releasePages = prefix }

// SetButton makes presses of the power button open the lock screen.
func (a *App) SetButton(button <-chan struct{}) { a.buttons = button }

// Run serves taps and updates until the user taps "Esci" twice or ctx ends.
func (a *App) Run(ctx context.Context, taps <-chan image.Point) error {
	for _, line := range kobo.PowerInfo() {
		log.Printf("power supply: %s", line)
	}
	a.battery = kobo.Battery()
	a.lastTouch = time.Now()
	go wifiAwake()
	a.updateLight(time.Time{})
	a.render(true)
	redraw := time.NewTimer(time.Hour)
	var redrawAt time.Time
	schedule := func(d time.Duration) {
		at := time.Now().Add(d)
		if redrawAt.IsZero() || at.Before(redrawAt) {
			redrawAt = at
			redraw.Reset(d)
		}
	}
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	minute := a.now().Minute()

	for {
		select {
		case <-ctx.Done():
			log.Printf("closing: %v", context.Cause(ctx))
			return ctx.Err()
		case <-a.src.Updates():
			schedule(settleDelay)
			a.updateLight(time.Now())
			a.powerSave()
			a.remoteUpdate(time.Now())
		case <-redraw.C:
			redrawAt = time.Time{}
			a.render(false)
		case version := <-a.found:
			a.available = version
			if a.forced(time.Now()) {
				a.forcedUntil = time.Time{}
				if a.install() {
					return ErrRestart
				}
				a.render(true)
			}
			if newer := version > 0; newer != a.updateReady {
				a.updateReady = newer
				schedule(0)
			}
		case <-a.buttons:
			log.Print("power button")
			locked := a.asleep
			a.userWake(time.Now())
			if locked {
				if a.open() {
					schedule(fixDelay)
				}
				continue
			}
			// A flash answers the press even if nothing else changed.
			a.render(true)
		case p, ok := <-taps:
			if !ok {
				return errors.New("touch input lost")
			}
			// Aimed at a screen that was not there yet.
			if time.Now().Before(a.deafUntil) {
				log.Printf("tap %v ignored: screen was redrawing", p)
				continue
			}
			locked := a.asleep
			a.userWake(time.Now())
			log.Printf("tap %v", p)
			if locked {
				// The first touch only opens the dashboard.
				if a.open() {
					schedule(fixDelay)
				}
				continue
			}
			exit, delay := a.tap(p)
			if exit {
				if a.restart {
					return ErrRestart
				}
				log.Print("closed with Esci")
				return nil
			}
			if delay >= 0 {
				schedule(delay)
			}
		case <-tick.C:
			now := time.Now()
			a.updateLight(now)
			if now.Sub(a.batteryLog) >= 10*time.Minute {
				// A record of the drain, to size the power supply.
				a.batteryLog = now
				if level := kobo.Battery(); level >= 0 {
					log.Printf("battery %d%% %.2fV %s", level, kobo.Voltage(), kobo.BatteryStatus())
				}
			}
			if a.returnHome(now) {
				schedule(0)
			}
			if a.frame.Countdown && now.Sub(a.rendered) >= ui.CountdownStep {
				schedule(0)
			}
			a.powerSave()
			a.checkUpdate(ctx, now)
			if a.updateByItself(now) {
				return ErrRestart
			}
			a.report(now)
			a.lockWhenIdle(now)
			if a.flushTemps(now) {
				schedule(0)
			}
			if a.armed.Kind != ui.None && now.After(a.armedUntil) {
				a.armed = ui.Action{}
				schedule(0)
			}
			if m := a.now().Minute(); m != minute {
				minute = m
				a.battery = kobo.Battery()
				if a.asleep {
					a.prepareAgain()
				}
				// A lock screen left up over midnight changes picture.
				if old := a.picturePath; a.asleep {
					if a.pickPicture(); a.picturePath != old {
						a.render(true)
					}
				}
				schedule(0)
			}
			if a.cfg.FullRefreshEvery > 0 && now.Sub(a.lastFlash) >= a.cfg.FullRefreshEvery {
				a.render(true)
			}
		}
	}
}

func (a *App) now() time.Time { return time.Now().In(a.loc) }

func (a *App) model() ui.Model {
	states, connected, err := a.src.Snapshot()
	m := ui.Model{
		Layout: a.src.Layout(), States: states,
		Config: a.cfg.Screensaver, Picture: a.picture, Connected: connected,
		Now: a.now(), View: a.view, Page: a.page, Pending: map[string]float64{},
		Armed: a.armed,
		// A version that installs by itself needs no button: Home Assistant
		// shows it, and can install it sooner.
		UpdateReady: a.updateReady && !a.autoUpdate, UpdateFailed: a.updateFailed,

		History: a.src.History(), Battery: a.battery, Events: a.src.Events(),
		Forecast: a.src.Forecast(),
	}
	switch {
	case errors.Is(err, ha.ErrAuth):
		m.Status = "Token non valido"
	case err != nil:
		m.Status = "Non connesso"
	default:
		m.Status = "Connessione…"
	}
	for id, p := range a.temps {
		if v, ok := states[id].Float("temperature"); ok && p.sent && math.Abs(v-p.value) < 0.01 {
			delete(a.temps, id)
			continue
		}
		m.Pending[id] = p.value
	}
	return m
}

// render draws the current model and refreshes only the areas that changed.
func (a *App) render(flash bool) {
	// The first drawing after unlocking brings the screen up to date.
	if since := a.unlocking; !since.IsZero() {
		a.unlocking = time.Time{}
		defer func() {
			a.unlock.fix = time.Since(since)
			log.Printf("up to date %v after the touch", a.unlock.fix.Round(10*time.Millisecond))
		}()
	}
	w, h := a.disp.Size()
	start := time.Now()
	old := a.frame
	model := a.model()
	var next ui.Frame
	if a.asleep {
		next = ui.RenderSleep(model, w, h)
	} else {
		next = ui.Render(model, w, h)
	}
	a.rendered = time.Now()
	a.frame = next
	if next.View >= 0 {
		a.view, a.page = next.View, next.Page
	}

	var changed []image.Rectangle
	if old.Image == nil || old.View != next.View || old.Page != next.Page || a.partials >= maxPartials {
		flash = true
	}
	if !flash {
		for _, r := range next.Regions {
			if !same(old.Image, next.Image, r.Rect) {
				changed = append(changed, r.Rect)
			}
		}
		if len(changed) == 0 {
			return
		}
		// Many separate updates are slower than a single one.
		if len(changed) > 6 {
			union := changed[0]
			for _, r := range changed[1:] {
				union = union.Union(r)
			}
			changed = []image.Rectangle{union}
		}
	}

	if flash {
		a.lastFlash, a.partials = time.Now(), 0
		drawn := time.Now()
		a.show(next.Image.Rect, screen.Flash) // returns when the panel is done
		a.drawTook, a.panelTook = drawn.Sub(start), time.Since(drawn)
		a.deafUntil = time.Now().Add(deafAfterFlash)
		return
	}
	for _, r := range changed {
		a.partials++
		a.show(r, screen.Quality)
	}
}

func (a *App) show(r image.Rectangle, mode screen.Mode) {
	if err := a.disp.Show(a.frame.Image, r, mode); err != nil {
		log.Printf("screen: %v", err)
	}
}

func same(a, b *image.Gray, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		i, j := a.PixOffset(r.Min.X, y), a.PixOffset(r.Max.X, y)
		if !bytes.Equal(a.Pix[i:j], b.Pix[i:j]) {
			return false
		}
	}
	return true
}

// tap handles one touch. delay < 0 means no redraw is needed.
func (a *App) tap(p image.Point) (exit bool, delay time.Duration) {
	region, ok := a.frame.Hit(p)
	if !ok {
		return false, -1
	}
	// Immediate feedback: only the touched area, with the fast waveform. The
	// next render sees the difference and restores or updates it.
	ui.Invert(a.frame.Image, region)
	a.show(region.Rect, screen.Fast)
	a.partials++

	act := region.Action
	// Any other touch cancels a pending confirmation.
	confirmed := a.armed == act
	a.armed = ui.Action{}
	states, _, _ := a.src.Snapshot()
	st := states[act.Entity]
	domain, _, _ := strings.Cut(act.Entity, ".")

	switch act.Kind {
	case ui.Exit:
		if confirmed {
			return true, 0
		}
		a.arm(act)
		return false, 0
	case ui.Update:
		if !confirmed {
			a.arm(act)
			return false, 0
		}
		if a.install() {
			a.restart = true
			return true, 0
		}
		return false, 0
	case ui.OpenCover:
		if !confirmed {
			a.arm(act)
			return false, 0
		}
		a.call("cover", "open_cover", act.Entity, nil)
	case ui.CloseCover:
		a.call("cover", "close_cover", act.Entity, nil)
	case ui.Show:
		a.view, a.page = act.View, 0
		return false, 0
	case ui.NextPage:
		a.page = (a.frame.Page + 1) % a.frame.Pages
		return false, 0
	case ui.Toggle:
		a.call(domain, "toggle", act.Entity, nil)
	case ui.Run:
		// Scripts can do a lot at once (open windows): they ask twice.
		if domain == "script" && !confirmed {
			a.arm(act)
			return false, 0
		}
		service := "turn_on"
		if domain == "button" || domain == "input_button" {
			service = "press"
		}
		a.call(domain, service, act.Entity, nil)
	case ui.Power:
		service := "turn_on"
		if st.State != "off" {
			service = "turn_off"
		}
		a.call("climate", service, act.Entity, nil)
	case ui.Mode:
		if mode := nextMode(st.Strings("hvac_modes"), st.State); mode != "" {
			a.call("climate", "set_hvac_mode", act.Entity, map[string]any{"hvac_mode": mode})
		}
	case ui.TempDown, ui.TempUp:
		a.changeTemp(act, st)
		return false, pressTime / 2
	}
	return false, pressTime
}

func (a *App) call(domain, service, entity string, data map[string]any) {
	log.Printf("call %s.%s %s %v", domain, service, entity, data)
	if err := a.src.Call(domain, service, entity, data); err != nil {
		log.Printf("call failed: %v", err)
	}
}

func (a *App) arm(act ui.Action) {
	a.armed, a.armedUntil = act, time.Now().Add(confirmWindow)
}

// returnHome goes back to the home view after a while without touches.
func (a *App) returnHome(now time.Time) bool {
	if a.cfg.ReturnHome <= 0 || a.view == ui.Home || now.Sub(a.lastTouch) < a.cfg.ReturnHome {
		return false
	}
	a.view, a.page = ui.Home, 0
	return true
}

// nextMode cycles through the active modes; "off" has its own button.
func nextMode(modes []string, current string) string {
	active := slices.DeleteFunc(slices.Clone(modes), func(m string) bool { return m == "off" })
	if len(active) == 0 {
		return ""
	}
	return active[(slices.Index(active, current)+1)%len(active)]
}

func (a *App) changeTemp(act ui.Action, st ha.State) {
	value, ok := st.Float("temperature")
	if p := a.temps[act.Entity]; p != nil {
		value, ok = p.value, true
	}
	if !ok {
		return
	}
	step, ok := st.Float("target_temp_step")
	if !ok || step <= 0 {
		step = 1
	}
	if act.Kind == ui.TempDown {
		step = -step
	}
	value += step
	if lo, ok := st.Float("min_temp"); ok {
		value = math.Max(value, lo)
	}
	if hi, ok := st.Float("max_temp"); ok {
		value = math.Min(value, hi)
	}
	now := time.Now()
	a.temps[act.Entity] = &pending{value: value, sendAt: now.Add(tempDelay), until: now.Add(tempExpiry)}
}

// flushTemps sends settled temperatures and drops unconfirmed ones. It
// reports whether the screen needs a redraw.
func (a *App) flushTemps(now time.Time) (dirty bool) {
	for id, p := range a.temps {
		switch {
		case !p.sent && now.After(p.sendAt):
			p.sent = true
			a.call("climate", "set_temperature", id, map[string]any{"temperature": p.value})
		case now.After(p.until):
			delete(a.temps, id)
			dirty = true
		}
	}
	return dirty
}
