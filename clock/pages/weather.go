package pages

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/internal/huegradient"
	"github.com/g-wilson/led/internal/weather"
)

var (
	colourDayName = color.RGBA{215, 0, 88, 255}

	colourTempLow  = huegradient.Gradient{BaseHue: 240}.Color(0)
	colourTempHigh = huegradient.Gradient{BaseHue: 80}.Color(0)

	colourSunGradient  = huegradient.Gradient{BaseHue: 40, Step: 40}
	colourMoonGradient = huegradient.Gradient{BaseHue: 280, Step: 40}
)

func hasWeather(s *State) bool {
	_, ok := s.Weather.Snapshot()
	return ok
}

// Today shows today's forecast.
type Today struct {
	p *gfx.Painter
}

func NewToday(p *gfx.Painter) Today {
	return Today{p: p}
}

func (pg Today) CanDraw(s *State, _ time.Time) bool {
	return hasWeather(s)
}

func (pg Today) Draw(c *image.RGBA, s *State, _ time.Time) error {
	w, ok := s.Weather.Snapshot()
	if !ok {
		return nil
	}
	pg.p.Text(c, image.Point{X: 0, Y: 8}, "Today", colourDayName)
	drawWeather(pg.p, c, w.Today)
	return nil
}

// Tomorrow shows tomorrow's forecast.
type Tomorrow struct {
	p *gfx.Painter
}

func NewTomorrow(p *gfx.Painter) Tomorrow {
	return Tomorrow{p: p}
}

func (pg Tomorrow) CanDraw(s *State, _ time.Time) bool {
	return hasWeather(s)
}

func (pg Tomorrow) Draw(c *image.RGBA, s *State, _ time.Time) error {
	w, ok := s.Weather.Snapshot()
	if !ok {
		return nil
	}
	pg.p.Text(c, image.Point{X: 0, Y: 8}, "Tomorrow", colourDayName)
	drawWeather(pg.p, c, w.Tomorrow)
	return nil
}

// Daylight shows today's sun and moon rise and set times.
type Daylight struct {
	p *gfx.Painter
}

func NewDaylight(p *gfx.Painter) Daylight {
	return Daylight{p: p}
}

func (pg Daylight) CanDraw(s *State, _ time.Time) bool {
	return hasWeather(s)
}

func (pg Daylight) Draw(c *image.RGBA, s *State, _ time.Time) error {
	tw, ok := s.Weather.Snapshot()
	if !ok {
		return nil
	}
	w := tw.Today
	r := pg.p
	loc := s.Location
	xOffset := 2

	sunrise := w.SunriseTime.In(loc).Format("15:04")
	sunset := w.SunsetTime.In(loc).Format("15:04")
	r.Text(c, image.Point{X: xOffset, Y: 8}, fmt.Sprintf(" Sunrise %s", sunrise), colourSunGradient.Color(0))
	r.Text(c, image.Point{X: xOffset, Y: 14}, fmt.Sprintf("  Sunset %s", sunset), colourSunGradient.Color(1))

	if !w.MoonriseTime.IsZero() {
		moonrise := w.MoonriseTime.In(loc).Format("15:04")
		r.Text(c, image.Point{X: xOffset, Y: 20}, fmt.Sprintf("Moonrise %s", moonrise), colourMoonGradient.Color(0))
	}
	if !w.MoonsetTime.IsZero() {
		moonset := w.MoonsetTime.In(loc).Format("15:04")
		r.Text(c, image.Point{X: xOffset, Y: 26}, fmt.Sprintf(" Moonset %s", moonset), colourMoonGradient.Color(1))
	}

	return nil
}

func drawWeather(r *gfx.Painter, c *image.RGBA, w weather.DayWeather) {
	yOffset := 15
	summaryStart := 36

	r.Text(c, image.Point{X: 0, Y: yOffset}, fmt.Sprintf("%02.foC", w.TemperatureLow), colourTempLow)
	r.Text(c, image.Point{X: 17, Y: yOffset}, fmt.Sprintf("%02.foC", w.TemperatureHigh), colourTempHigh)

	// Underneath temperatures, always shows
	if w.Cloudy {
		r.Text(c, image.Point{X: 0, Y: yOffset + 7}, "Cloudy", color.RGBA{179, 161, 136, 255})
	} else {
		r.Text(c, image.Point{X: 0, Y: yOffset + 7}, "Sunny", color.RGBA{255, 213, 0, 255})
	}

	// To the right, conditionally shows
	if w.Snowy {
		r.Text(c, image.Point{X: summaryStart, Y: yOffset}, "Snow", color.RGBA{255, 255, 255, 255})
	} else if w.Rainy {
		r.Text(c, image.Point{X: summaryStart, Y: yOffset}, "Rain", color.RGBA{0, 113, 237, 255})
	}
	if w.Windy {
		r.Text(c, image.Point{X: summaryStart, Y: yOffset + 7}, "Windy", color.RGBA{0, 247, 255, 255})
	}

	// Humidity, hidden for now
	// r.Text(c, image.Point{X: summaryStart + 15, Y: yOffset}, fmt.Sprintf("H%02.f", (w.Humidity*100)), color.RGBA{230, 77, 0, 255})
}
