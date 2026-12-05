package clock

import (
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/clock/pages"
)

const defaultSlot = 5 * time.Second

// catalogue holds the pages rules build rotations from. Area pages are made
// per evaluation because the set of areas can change while running.
type catalogue struct {
	painter    *gfx.Painter
	today      pages.Page
	tomorrow   pages.Page
	daylight   pages.Page
	moon       pages.Page
	countdown  pages.Page
	diagnostic pages.Page
	airQuality pages.Page
	nowPlaying pages.Page
}

func newCatalogue(p *gfx.Painter) catalogue {
	return catalogue{
		painter:    p,
		today:      pages.NewToday(p),
		tomorrow:   pages.NewTomorrow(p),
		daylight:   pages.NewDaylight(p),
		moon:       pages.NewMoon(p),
		countdown:  pages.NewCountdown(p),
		diagnostic: pages.NewDiagnostics(p),
		airQuality: pages.NewAirQuality(p),
		nowPlaying: pages.NewNowPlaying(p),
	}
}

// rules returns the rules in priority order. Add new scenarios here.
func (c catalogue) rules(debug bool) []Rule {
	rules := []Rule{}
	if !debug {
		rules = append(rules, overnightRule)
	}
	return append(rules, c.mediaRule, c.defaultRule)
}

func overnightRule(s *pages.State, now time.Time) (Rotation, bool) {
	if !isOvernight(now.In(s.Location)) {
		return Rotation{}, false
	}
	return Rotation{Name: "overnight", Blank: true}, true
}

func isOvernight(local time.Time) bool {
	h := local.Hour()
	return h >= 22 || h < 6
}

func (c catalogue) mediaRule(s *pages.State, _ time.Time) (Rotation, bool) {
	snap, ok := s.Media.Snapshot()
	if !ok {
		return Rotation{}, false
	}
	if _, playing := snap.Playing(); !playing {
		return Rotation{}, false
	}

	// media is playing, so use this rotation.
	return Rotation{
		Name: "media",
		Slots: []Slot{
			{Page: c.today, Duration: 5 * time.Second},
			{Page: c.nowPlaying, Duration: 10 * time.Second},
		},
	}, true
}

func (c catalogue) defaultRule(s *pages.State, _ time.Time) (Rotation, bool) {
	slots := []Slot{
		{Page: c.diagnostic, Duration: defaultSlot},
		{Page: c.today, Duration: defaultSlot},
		{Page: c.tomorrow, Duration: defaultSlot},
		{Page: c.daylight, Duration: defaultSlot},
		{Page: c.airQuality, Duration: defaultSlot},
		{Page: c.countdown, Duration: defaultSlot},
		{Page: c.moon, Duration: defaultSlot},
	}

	// sensors available, so add each area as a page to the rotation.
	if snap, ok := s.Sensors.Snapshot(); ok {
		for _, name := range snap.AreaNames() {
			slots = append(slots, Slot{Page: pages.NewArea(c.painter, name), Duration: defaultSlot})
		}
	}

	return Rotation{Name: "default", Slots: slots}, true
}
