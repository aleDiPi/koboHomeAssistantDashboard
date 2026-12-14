package ha

import (
	"slices"
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/config"
)

func TestParseDashboard(t *testing.T) {
	l, err := parseDashboard([]byte(`{"views":[
	 {"title":"Casa","type":"sections",
	  "badges":["binary_sensor.a",{"type":"entity","entity":"cover.b","name":"Roof"}],
	  "sections":[{"cards":[
	    {"type":"heading","heading":"Temps"},
	    {"type":"sensor","entity":"sensor.t","name":"Out"},
	    {"type":"calendar","entities":["calendar.c"]}]}]},
	 {"title":"Mixed","cards":[
	  {"type":"vertical-stack","cards":[
	    {"type":"tile","entity":"light.x","icon":"mdi:sofa","name":{"type":"entity"}},
	    {"type":"entities","entities":["switch.y",{"entity":"climate.z","name":"AC"},"weather.skipped"]}]},
	  {"type":"conditional","card":{"type":"tile","entity":"cover.v"}}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Pages) != 2 || len(l.Notifications) != 2 || l.Notifications[1].Name != "Roof" {
		t.Fatalf("%+v", l)
	}
	home, mixed := l.Pages[0], l.Pages[1]
	if home.Sensors[0].Name != "Out" || home.Calendars[0].Entity != "calendar.c" {
		t.Errorf("home %+v", home)
	}
	if len(mixed.Lights) != 2 || mixed.Lights[0].Icon != "mdi:sofa" || mixed.Climate[0].Name != "AC" || len(mixed.Windows) != 1 {
		t.Errorf("mixed %+v", mixed)
	}
	if _, err := parseDashboard([]byte(`{"views":[]}`)); err == nil {
		t.Error("an empty dashboard must be rejected")
	}
}

func TestScriptWithTimer(t *testing.T) {
	l, err := parseDashboard([]byte(`{"views":[{"cards":[
	 {"type":"tile","entity":"script.air","kobo_timer":"input_number.minutes"},
	 {"type":"tile","entity":"script.other","kobo_timer":5}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := l.Pages[0].Actions
	if len(a) != 2 || a[0].Timer != "input_number.minutes" || a[1].Timer != "5" || len(l.Pages[0].Lights) != 0 {
		t.Errorf("%+v", l.Pages[0])
	}
}

func TestDashboardSettings(t *testing.T) {
	for raw, want := range map[string]time.Duration{"1m": time.Minute, "1s": 0, "soon": 0} {
		l, err := parseDashboard([]byte(`{"kobo_lock_after":"` + raw + `","kobo_saving_when":"input_boolean.x",
			"views":[{"cards":[{"entity":"light.a"}]}]}`))
		if err != nil || l.LockAfter != want || l.SavingWhen != "input_boolean.x" {
			t.Errorf("%s: %v %q %v", raw, l.LockAfter, l.SavingWhen, err)
		}
	}
}

func TestSensorWithHumidity(t *testing.T) {
	l, err := parseDashboard([]byte(`{"views":[{"cards":[
	 {"type":"sensor","entity":"sensor.t","kobo_humidity":"sensor.h"}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if s := l.Pages[0].Sensors; len(s) != 1 || s[0].Humidity != "sensor.h" {
		t.Errorf("%+v", s)
	}
	if !slices.Contains(config.Default().Watched(l), "sensor.h") {
		t.Error("humidity not watched")
	}
}
