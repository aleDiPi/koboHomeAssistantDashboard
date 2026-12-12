package app

import (
	"log"
	"strconv"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/kobo"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/update"
)

const (
	reportEvery = time.Minute      // even if nothing changed
	reportCheck = 10 * time.Second // how often changes are looked for
)

// deviceState is what is published about the Kobo itself.
type deviceState struct {
	battery  int
	voltage  float64 // volts, 0 if unknown
	plugged  bool
	light    int // -1 if the light is not managed
	asleep   bool
	saving   bool
	governor string // as read from the processor, empty if unknown
	mhz      int
	cpu      string // clocks and governors the processor offers
	version  string
	unlock   unlockTimes // zero until the screen has been unlocked once
	prepared time.Duration
	latest   string // newest version known, empty when updates are off
}

// due decides whether to publish now: on every change and once a minute. On
// battery too, as a smart plug may be charging the device by these readings.
func due(now, last time.Time, current, sent deviceState) bool {
	// The voltage jitters all the time: it travels with the other reasons.
	current.voltage, sent.voltage = 0, 0
	// So does the clock, which changes with every bit of work.
	current.mhz, sent.mhz = 0, 0
	return last.IsZero() || current != sent || now.Sub(last) >= reportEvery
}

func sensors(s deviceState) []ha.Sensor {
	attr := func(name string, extra ...string) map[string]any {
		m := map[string]any{"friendly_name": name}
		for i := 0; i+1 < len(extra); i += 2 {
			m[extra[i]] = extra[i+1]
		}
		return m
	}
	plugged, mode := "off", "attivo"
	if s.plugged {
		plugged = "on"
	}
	switch {
	case s.saving:
		mode = "risparmio"
	case s.asleep:
		mode = "blocco"
	}
	out := []ha.Sensor{
		{Entity: "sensor.kobo_batteria", State: strconv.Itoa(s.battery),
			Attr: attr("Kobo batteria", "unit_of_measurement", "%", "device_class", "battery", "state_class", "measurement")},
		{Entity: "binary_sensor.kobo_alimentazione", State: plugged,
			Attr: attr("Kobo alimentazione", "device_class", "plug")},
		{Entity: "sensor.kobo_modalita", State: mode, Attr: attr("Kobo modalità", "icon", "mdi:sleep")},
	}
	// The Glo reports a percentage where the voltage should be: publish only
	// what can be the voltage of a lithium cell.
	if s.voltage >= 2.5 && s.voltage <= 5 {
		out = append(out, ha.Sensor{Entity: "sensor.kobo_tensione_batteria", State: strconv.FormatFloat(s.voltage, 'f', 2, 64),
			Attr: attr("Kobo tensione batteria", "unit_of_measurement", "V", "device_class", "voltage", "state_class", "measurement")})
	}
	if s.governor != "" {
		out = append(out, ha.Sensor{Entity: "sensor.kobo_governor", State: s.governor,
			Attr: attr("Kobo governor", "icon", "mdi:cpu-32-bit")})
	}
	if s.mhz > 0 {
		out = append(out, ha.Sensor{Entity: "sensor.kobo_frequenza", State: strconv.Itoa(s.mhz),
			Attr: attr("Kobo frequenza", "unit_of_measurement", "MHz", "device_class", "frequency", "state_class", "measurement")})
	}
	if s.cpu != "" {
		out = append(out, ha.Sensor{Entity: "sensor.kobo_processore", State: s.cpu,
			Attr: attr("Kobo processore", "icon", "mdi:cpu-32-bit")})
	}
	for _, m := range []struct {
		id, name string
		took     time.Duration
	}{
		{"sblocco", "Kobo sblocco", s.unlock.total},
		{"sblocco_disegno", "Kobo sblocco disegno", s.unlock.draw},
		{"sblocco_schermo", "Kobo sblocco schermo", s.unlock.screen},
		{"sblocco_copia", "Kobo sblocco copia", s.unlock.copy},
		{"sblocco_modifiche", "Kobo sblocco dati aggiornati", s.unlock.fix},
		{"preparazione", "Kobo preparazione schermata", s.prepared},
	} {
		// The preparation is known from the first lock, the rest from the
		// first unlock.
		if m.took == 0 && (s.unlock.total == 0 || m.id == "preparazione") {
			continue
		}
		out = append(out, ha.Sensor{Entity: "sensor.kobo_" + m.id, State: strconv.FormatInt(m.took.Milliseconds(), 10),
			Attr: attr(m.name, "unit_of_measurement", "ms", "device_class", "duration", "state_class", "measurement")})
	}
	if s.light >= 0 {
		out = append(out, ha.Sensor{Entity: "sensor.kobo_luce", State: strconv.Itoa(s.light),
			Attr: attr("Kobo luce schermo", "unit_of_measurement", "%", "icon", "mdi:brightness-6")})
	}
	if s.version != "" {
		out = append(out, ha.Sensor{Entity: "sensor.kobo_versione", State: s.version,
			Attr: attr("Kobo versione", "icon", "mdi:tag")})
		for i := range out {
			out[i].Software = s.version
		}
	}
	return out
}

// report publishes the device sensors when due. It does not block.
func (a *App) report(now time.Time) {
	if !a.cfg.Power.Report || now.Sub(a.reportChecked) < reportCheck {
		return
	}
	a.reportChecked = now
	_, connected, _ := a.src.Snapshot()
	battery := a.batteryLevel()
	if !connected || battery < 0 { // no battery: not running on the device
		return
	}
	current := deviceState{battery: battery, voltage: kobo.Voltage(), plugged: a.plugged(), light: a.light, asleep: a.asleep,
		saving: a.saving}
	current.governor, current.mhz = kobo.Processor()
	current.cpu = kobo.Frequencies()
	current.version = a.version
	current.unlock, current.prepared = a.unlock, a.prepareTook
	if !a.cfg.Frontlight.Manage {
		current.light = -1
	}
	if a.updater != nil {
		current.latest = a.version
		if a.available > 0 {
			current.latest = update.Name(a.available)
		}
	}
	if !due(now, a.reported, current, a.sent) {
		return
	}
	a.reported, a.sent = now, current
	out := sensors(current)
	if current.latest != "" {
		page := ""
		if a.releasePages != "" {
			page = a.releasePages + current.latest
		}
		out = append(out,
			ha.Sensor{Entity: ha.UpdateEntity, State: current.latest, Software: current.version,
				Attr: map[string]any{"friendly_name": "Kobo aggiornamento", "release_url": page}},
			ha.Sensor{Entity: ha.UpdateRequest, Software: current.version,
				Attr: map[string]any{"friendly_name": "Kobo richiesta aggiornamento",
					"device_class": "timestamp", "entity_category": "diagnostic"}})
	}
	go func() {
		if err := a.src.Report(out); err != nil {
			log.Printf("report: %v", err)
		}
	}()
}
