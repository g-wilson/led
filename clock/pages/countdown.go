package pages

import (
	"image"
	"image/color"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/internal/calendar"
	"github.com/g-wilson/led/internal/huegradient"

	"golang.org/x/image/draw"
)

var (
	colourEventName = huegradient.Gradient{BaseHue: 260}.Color(0)
	colourCountdown = color.RGBA{215, 0, 0, 255}
)

// Countdown shows time remaining until the next calendar event.
type Countdown struct {
	p *gfx.Painter
}

func NewCountdown(p *gfx.Painter) Countdown {
	return Countdown{p: p}
}

func (pg Countdown) CanDraw(s *State, now time.Time) bool {
	_, ok := nextEvent(s, now)
	return ok
}

func (pg Countdown) Draw(c *image.RGBA, s *State, f Frame) error {
	now := f.Now
	event, ok := nextEvent(s, now)
	if !ok {
		return nil
	}

	if event.Image != nil {
		draw.Draw(c, c.Bounds(), event.Image, image.Point{X: -44, Y: -9}, draw.Over)
	}
	halfway := 32 - int(float64((4*len(event.Name))/2))
	pg.p.Text(c, image.Point{X: halfway, Y: 15}, event.Name, colourEventName)
	pg.p.Text(c, image.Point{X: 10, Y: 22}, formatDuration(event.Until(now)), colourCountdown)

	return nil
}

func nextEvent(s *State, now time.Time) (calendar.Event, bool) {
	events, ok := s.Calendar.Snapshot()
	if !ok {
		return calendar.Event{}, false
	}
	return events.Next(now)
}
