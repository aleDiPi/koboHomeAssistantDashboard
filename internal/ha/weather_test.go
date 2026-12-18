package ha

import (
	"slices"
	"testing"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/config"
)

func TestForecast(t *testing.T) {
	got, err := parseForecast([]byte(`{"context":{},"response":{"weather.w":{"forecast":[
	 {"datetime":"2026-12-19T11:00:00+00:00","condition":"cloudy","precipitation":18.5}]}}}`))
	if err != nil || len(got) != 1 || got[0].Condition != "cloudy" || got[0].Precipitation != 18.5 || got[0].Time.Day() != 19 {
		t.Errorf("%+v %v", got, err)
	}
	l, err := parseDashboard([]byte(`{"kobo_weather":"weather.w","views":[{"cards":[{"entity":"light.a"}]}]}`))
	if err != nil || l.Weather != "weather.w" || !slices.Contains(config.Default().Watched(l), "weather.w") {
		t.Errorf("%q %v", l.Weather, err)
	}
}
