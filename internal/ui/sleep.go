package ui

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/aleDiPi/koboHomeAssistantDashboard/internal/config"
	xdraw "golang.org/x/image/draw"
)

// special is the view of the screens that are not pages.
const special View = -1

func blank(w, h int) Frame {
	img := image.NewGray(image.Rect(0, 0, w, h))
	fill(img, img.Rect, white)
	return Frame{Image: img, View: special, Pages: 1}
}

// reading is a temperature for the standby screen.
func reading(m Model, entity string) string {
	if v, err := strconv.ParseFloat(m.States[entity].State, 64); err == nil {
		return number(v) + "°"
	}
	return "--"
}

var (
	longWeekdays = [...]string{"domenica", "lunedì", "martedì", "mercoledì", "giovedì", "venerdì", "sabato"}
)

// Sizes of the boxes in the top right corner of the lock screen.
const (
	cornerEdge   = 16
	cornerWidth  = 264
	tempsHeight  = 82
	clockHeight  = 112
	cornerGap    = 12
	rainHeight   = 72
	cornerBottom = cornerEdge + tempsHeight + cornerGap + clockHeight + cornerGap + rainHeight
)

// clock draws the time and the day in a box at the right, from top down.
func clock(img *image.Gray, m Model, w, top int) {
	box := image.Rect(w-cornerEdge-cornerWidth, top, w-cornerEdge, top+clockHeight)
	card(img, box, 20, 2, white, black)
	inner := box.Inset(8)
	text(img, face(true, 60), m.Now.Format("15:04"), inner, top+44, center, black)
	day := fmt.Sprintf("%s %d %s", longWeekdays[m.Now.Weekday()], m.Now.Day(), longMonths[m.Now.Month()-1])
	text(img, face(false, 22), day, inner, top+90, center, darkGray)
}

// temperatures draws the readings side by side, alike, in one box in the top
// right corner. It returns where the next box can start.
func temperatures(img *image.Gray, m Model, w int) int {
	var columns []config.Item
	for _, c := range []config.Item{m.Config.Indoor, m.Config.Outdoor} {
		if c.Entity != "" {
			columns = append(columns, c)
		}
	}
	if len(columns) == 0 {
		return cornerEdge
	}
	const width = cornerWidth / 2
	box := image.Rect(w-cornerEdge-width*len(columns), cornerEdge, w-cornerEdge, cornerEdge+tempsHeight)
	card(img, box, 20, 2, white, black)
	for i, c := range columns {
		x := box.Min.X + i*width
		cell := image.Rect(x+6, box.Min.Y, x+width-6, box.Max.Y)
		text(img, face(false, 20), c.Name, cell, box.Min.Y+20, center, darkGray)
		text(img, face(true, 36), reading(m, c.Entity), cell, box.Min.Y+54, center, black)
		if i > 0 {
			fill(img, image.Rect(x, box.Min.Y+14, x+2, box.Max.Y-14), midGray)
		}
	}
	return box.Max.Y + cornerGap
}

// tag writes s on a white pill, so that it reads over any picture.
func tag(img *image.Gray, s string, size, x, y int, a align) {
	f := face(true, size)
	width, height := measure(f, s)+32, size+22
	switch a {
	case right:
		x -= width
	case center:
		x -= width / 2
	}
	r := image.Rect(x, y, x+width, y+height)
	card(img, r, float64(height)/2, 2, white, black)
	text(img, f, s, r.Inset(6), y+height/2, center, black)
}

// RenderSleep draws the lock screen: a picture, the temperatures in small, and
// how to open it.
func RenderSleep(m Model, w, h int) Frame {
	f := blank(w, h)
	img := f.Image

	if p := m.Picture; p != nil {
		at := image.Pt((w-p.Rect.Dx())/2, (h-p.Rect.Dy())/2)
		xdraw.Draw(img, p.Rect.Add(at), p, image.Point{}, xdraw.Src)
	} else {
		icon(img, "sleep", 140, w/2, h*35/100, black)
		text(img, face(true, 54), "In standby", img.Rect, h*55/100, center, black)
	}

	top := temperatures(img, m, w)
	clock(img, m, w, top)
	rainBoxes(img, m, w, top+clockHeight+cornerGap)
	// Alerts, such as an open window, only while there is one.
	if labels := notices(m); len(labels) > 0 {
		tag(img, strings.Join(labels, " · "), 22, w/2, h-96, center)
	}
	foot := "Tocca per aprire"
	if m.Battery >= 0 {
		foot += fmt.Sprintf(" · %d%%", m.Battery)
	}
	tag(img, foot, 19, w/2, h-48, center)
	// Areas kept current while awake: nothing here can be tapped.
	f.Regions = []Region{
		{Rect: image.Rect(w/2, 0, w, cornerBottom+cornerGap)},
		{Rect: image.Rect(0, h-100, w, h)},
	}
	return f
}

// RenderUpdating stays up while a new version is downloaded and installed.
func RenderUpdating(w, h int) Frame {
	f := blank(w, h)
	all := image.Rect(24, 0, w-24, h)
	icon(f.Image, "download", 120, w/2, h*30/100, black)
	text(f.Image, face(true, 54), "Aggiorno la dashboard…", all, h*52/100, center, black)
	text(f.Image, face(false, 28), "Non spegnere il Kobo: si riavvia da sola", all, h*62/100, center, darkGray)
	return f
}
