package ui

import (
	"image"
	"time"
)

// wet tells whether a weather condition means rain.
func wet(condition string) bool {
	switch condition {
	case "rainy", "pouring", "lightning-rainy", "snowy-rainy", "hail":
		return true
	}
	return false
}

// rain tells whether it rains today, now or by the forecast, and whether it is
// expected to tomorrow. The condition of a day can be "cloudy" with plenty of
// rain, so the millimetres count too.
func rain(m Model) (today, tomorrow bool) {
	if m.Layout.Weather == "" {
		return false, false
	}
	today = wet(m.States[m.Layout.Weather].State)
	date := func(t time.Time) string { return t.In(m.Now.Location()).Format(time.DateOnly) }
	for _, f := range m.Forecast {
		if !wet(f.Condition) && (f.Precipitation < 1 || f.Condition == "snowy") {
			continue
		}
		switch date(f.Time) {
		case date(m.Now):
			today = true
		case date(m.Now.AddDate(0, 0, 1)):
			tomorrow = true
		}
	}
	return today, tomorrow
}

// rainBoxes draws from top down, at the right, a framed icon for rain today
// and one, with a calendar, for rain tomorrow.
func rainBoxes(img *image.Gray, m Model, w, top int) {
	today, tomorrow := rain(m)
	right := w - cornerEdge
	box := func(icons ...string) {
		const step = 52
		r := image.Rect(right-step*len(icons)-20, top, right, top+rainHeight)
		card(img, r, 20, 2, white, black)
		for i, name := range icons {
			icon(img, name, 44, r.Min.X+10+step*i+step/2, top+rainHeight/2, black)
		}
		right = r.Min.X - cornerGap
	}
	if tomorrow {
		box("weather-pouring", "calendar")
	}
	if today {
		box("weather-pouring")
	}
}
