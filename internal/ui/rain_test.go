package ui

import (
	"testing"
	"time"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/config"
	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/ha"
)

func TestRain(t *testing.T) {
	now := time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)
	day := func(after int, condition string, mm float64) ha.Forecast {
		return ha.Forecast{Time: now.AddDate(0, 0, after), Condition: condition, Precipitation: mm}
	}
	for name, c := range map[string]struct {
		state           string
		forecast        []ha.Forecast
		today, tomorrow bool
	}{
		"dry":                  {"cloudy", []ha.Forecast{day(0, "sunny", 0), day(1, "cloudy", 0.4), day(2, "rainy", 9)}, false, false},
		"raining now":          {"pouring", nil, true, false},
		"later today":          {"cloudy", []ha.Forecast{day(0, "rainy", 0)}, true, false},
		"cloudy with rain":     {"cloudy", []ha.Forecast{day(1, "cloudy", 18.5)}, false, true},
		"snow is not rain":     {"snowy", []ha.Forecast{day(1, "snowy", 5)}, false, false},
		"yesterday is ignored": {"sunny", []ha.Forecast{day(-1, "rainy", 5)}, false, false},
	} {
		m := Model{Now: now, Layout: config.Layout{Weather: "weather.w"}, Forecast: c.forecast,
			States: map[string]ha.State{"weather.w": {State: c.state}}}
		if today, tomorrow := rain(m); today != c.today || tomorrow != c.tomorrow {
			t.Errorf("%s: %v %v", name, today, tomorrow)
		}
	}
}
