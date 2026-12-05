package clock

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/clock/pages"
	"github.com/g-wilson/led/config"

	"golang.org/x/image/draw"
)

var colourClockLine = color.RGBA{200, 200, 200, 255}

// ClockRenderer draws the clock line and whichever page the scheduler picks.
type ClockRenderer struct {
	painter   *gfx.Painter
	state     *pages.State
	scheduler *Scheduler
}

func New(ctx context.Context, cfg *config.Settings) (*ClockRenderer, error) {
	painter, err := gfx.New()
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return nil, fmt.Errorf("cannot determine timezone: %w", err)
	}

	state, err := startAgents(ctx, cfg, location)
	if err != nil {
		return nil, err
	}

	return &ClockRenderer{
		painter:   painter,
		state:     state,
		scheduler: NewScheduler(state, newCatalogue(painter).rules(cfg.Debug)),
	}, nil
}

// DrawFrame renders the current clock display into the provided target buffer.
func (r *ClockRenderer) DrawFrame(c *image.RGBA) error {
	now := time.Now()

	draw.Draw(c, c.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)

	page, started, blank := r.scheduler.Current(now)
	if blank {
		return nil
	}

	r.painter.Text(c, image.Point{X: 0, Y: -1}, now.In(r.state.Location).Format("15:04 Mon 2 Jan"), colourClockLine)

	if page == nil {
		return nil
	}

	return page.Draw(c, r.state, pages.Frame{Now: now, Elapsed: now.Sub(started)})
}
