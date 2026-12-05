package pages

import (
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/internal/diagnostics"
	"github.com/g-wilson/led/internal/huegradient"
)

var (
	diagGreen  = huegradient.Gradient{BaseHue: 150}.Color(0)
	diagYellow = huegradient.Gradient{BaseHue: 100}.Color(0)
	diagOrange = huegradient.Gradient{BaseHue: 50}.Color(0)
	diagRed    = huegradient.Gradient{BaseHue: 26}.Color(0)
)

// Diagnostics shows connectivity health. It only appears when connectivity is unhealthy.
type Diagnostics struct {
	p *gfx.Painter
}

func NewDiagnostics(p *gfx.Painter) Diagnostics {
	return Diagnostics{p: p}
}

func (pg Diagnostics) CanDraw(s *State, now time.Time) bool {
	status, ok := s.Diagnostics.Snapshot()
	return ok && status.Unhealthy(now)
}

func (pg Diagnostics) Draw(c *image.RGBA, s *State, f Frame) error {
	now := f.Now
	status, ok := s.Diagnostics.Snapshot()
	if !ok {
		return nil
	}

	sinceText, sinceColor := diagSinceText(status, now)
	pingText, pingColor := diagPingText(status)

	pg.p.Text(c, image.Point{X: 1, Y: 10}, sinceText, sinceColor)
	pg.p.Text(c, image.Point{X: 1, Y: 18}, pingText, pingColor)

	return nil
}

func diagSinceText(status diagnostics.Status, now time.Time) (string, color.RGBA) {
	if status.LastHealthyAt.IsZero() {
		return "Last ok never", diagRed
	}

	since := now.Sub(status.LastHealthyAt)
	sinceText := fmt.Sprintf("Last ok %s", formatShortDuration(since))

	if status.IsStale(now) {
		return sinceText, diagRed
	}

	return sinceText, diagGreen
}

func diagPingText(status diagnostics.Status) (string, color.RGBA) {
	if !status.LastPingOk {
		return "Ping n/a", diagRed
	}

	pingText := fmt.Sprintf("Ping %dms", status.LastPing.Milliseconds())
	level := status.PingLevel()

	return pingText, diagPingColor(level)
}

func diagPingColor(level diagnostics.PingLevel) color.RGBA {
	switch level {
	case diagnostics.PingLevelGreen:
		return diagGreen
	case diagnostics.PingLevelYellow:
		return diagYellow
	case diagnostics.PingLevelOrange:
		return diagOrange
	default:
		return diagRed
	}
}
