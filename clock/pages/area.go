package pages

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/internal/huegradient"
)

var sensorGradient = huegradient.Gradient{BaseHue: 60, Step: 50}

// Area shows the sensors in one Home Assistant area.
type Area struct {
	p    *gfx.Painter
	name string
}

func NewArea(p *gfx.Painter, name string) Area {
	return Area{p: p, name: name}
}

func (pg Area) CanDraw(s *State, _ time.Time) bool {
	snap, ok := s.Sensors.Snapshot()
	if !ok {
		return false
	}
	_, ok = snap.Area(pg.name)
	return ok
}

func (pg Area) Draw(c *image.RGBA, s *State, f Frame) error {
	pg.p.Text(c, image.Point{X: 0, Y: 5}, pg.name, color.RGBA{215, 0, 88, 255})

	snap, ok := s.Sensors.Snapshot()
	if !ok {
		return nil
	}
	as, ok := snap.Area(pg.name)
	if !ok {
		return nil
	}

	for i, sensor := range as.Sensors {
		y := 12 + (i * 6)
		line := fmt.Sprintf("%s %s%s", shortenSensorName(sensor.Name), sensor.State, sensor.Unit)
		pg.p.ScrollText(c, image.Point{X: 0, Y: y}, c.Bounds().Dx(), line, sensorGradient.Color(i), f.Elapsed)
	}

	return nil
}

// shortenSensorName turns "main bedroom temperature" into "temp".
func shortenSensorName(s string) string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return s
	}
	w := []rune(words[len(words)-1])
	if len(w) > 4 {
		return string(w[:4])
	}
	return string(w)
}
