package pages

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/g-wilson/led/clock/gfx"
)

// AirQuality shows the latest air quality reading.
type AirQuality struct {
	p *gfx.Painter
}

func NewAirQuality(p *gfx.Painter) AirQuality {
	return AirQuality{p: p}
}

func (pg AirQuality) CanDraw(s *State, _ time.Time) bool {
	_, ok := s.AirQuality.Snapshot()
	return ok
}

func (pg AirQuality) Draw(c *image.RGBA, s *State, _ time.Time) error {
	air, ok := s.AirQuality.Snapshot()
	if !ok {
		return nil
	}

	pg.p.Text(c, image.Point{X: 0, Y: 8}, "Air Quality", color.RGBA{180, 180, 180, 255})

	aqiText := fmt.Sprintf("AQI %s %s", air.AQI.Value, air.AQI.Level)
	pg.p.Text(c, image.Point{X: 0, Y: 14}, aqiText, air.AQI.Color)

	pm25Text := fmt.Sprintf("PM2.5 %s", air.PM25.Value)
	pg.p.Text(c, image.Point{X: 0, Y: 20}, pm25Text, air.PM25.Color)

	o3Text := fmt.Sprintf("O3 %s", air.O3.Value)
	pg.p.Text(c, image.Point{X: 0, Y: 26}, o3Text, air.O3.Color)

	return nil
}
