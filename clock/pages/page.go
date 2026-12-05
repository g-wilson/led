// Package pages holds the screens the clock can show. Pages read state but
// never change it, and decide for themselves whether they have anything to draw.
package pages

import (
	"image"
	"time"

	"github.com/g-wilson/led/internal/airmatters"
	"github.com/g-wilson/led/internal/calendar"
	"github.com/g-wilson/led/internal/clockstate"
	"github.com/g-wilson/led/internal/diagnostics"
	"github.com/g-wilson/led/internal/hamediaplayer"
	"github.com/g-wilson/led/internal/hasensors"
	"github.com/g-wilson/led/internal/weather"
)

// State is the read-only view of everything the agents know. Every source is
// always non-nil; an unconfigured agent is a clockstate.Missing source.
type State struct {
	Weather     clockstate.Source[weather.TwoDayWeather]
	Diagnostics clockstate.Source[diagnostics.Status]
	Sensors     clockstate.Source[hasensors.Snapshot]
	Media       clockstate.Source[hamediaplayer.Snapshot]
	AirQuality  clockstate.Source[airmatters.AirCondition]
	Calendar    clockstate.Source[calendar.Events]
	Location    *time.Location
}

// Page draws one screen.
type Page interface {
	// CanDraw reports whether the page has anything worth showing. It is
	// checked once at the start of each slot.
	CanDraw(s *State, now time.Time) bool
	// Draw renders the page. It must cope with state disappearing after CanDraw.
	Draw(c *image.RGBA, s *State, f Frame) error
}

// Frame is the timing of the frame being drawn.
type Frame struct {
	Now time.Time
	// Elapsed is the time since the page came on screen, for animation.
	Elapsed time.Duration
}
