package clock

import (
	"testing"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/clock/pages"
	"github.com/g-wilson/led/internal/airmatters"
	"github.com/g-wilson/led/internal/calendar"
	"github.com/g-wilson/led/internal/clockstate"
	"github.com/g-wilson/led/internal/diagnostics"
	"github.com/g-wilson/led/internal/hamediaplayer"
	"github.com/g-wilson/led/internal/hasensors"
	"github.com/g-wilson/led/internal/weather"
)

func emptyState() *pages.State {
	return &pages.State{
		Weather:     clockstate.Missing[weather.TwoDayWeather](),
		Diagnostics: clockstate.Missing[diagnostics.Status](),
		Sensors:     clockstate.Missing[hasensors.Snapshot](),
		Media:       clockstate.Missing[hamediaplayer.Snapshot](),
		AirQuality:  clockstate.Missing[airmatters.AirCondition](),
		Calendar:    clockstate.Fixed(calendar.Events{}),
		Location:    time.UTC,
	}
}

func pick(t *testing.T, rules []Rule, s *pages.State, now time.Time) Rotation {
	t.Helper()
	for _, rule := range rules {
		if r, ok := rule(s, now); ok {
			return r
		}
	}
	t.Fatal("no rule matched")
	return Rotation{}
}

func testCatalogue(t *testing.T) catalogue {
	t.Helper()
	p, err := gfx.New()
	if err != nil {
		t.Fatal(err)
	}
	return newCatalogue(p)
}

var (
	midday    = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	lateNight = time.Date(2026, 12, 5, 23, 0, 0, 0, time.UTC)
)

func TestRules(t *testing.T) {
	c := testCatalogue(t)
	playing := emptyState()
	playing.Media = clockstate.Fixed(hamediaplayer.Snapshot{Players: []hamediaplayer.MediaPlayerState{{State: "playing"}}})
	paused := emptyState()
	paused.Media = clockstate.Fixed(hamediaplayer.Snapshot{Players: []hamediaplayer.MediaPlayerState{{State: "paused"}}})

	tests := []struct {
		name  string
		debug bool
		state *pages.State
		now   time.Time
		want  string
	}{
		{"default when nothing else applies", false, emptyState(), midday, "default"},
		{"overnight blanks", false, emptyState(), lateNight, "overnight"},
		{"debug disables overnight", true, emptyState(), lateNight, "default"},
		{"overnight beats media", false, playing, lateNight, "overnight"},
		{"media while playing", false, playing, midday, "media"},
		{"paused is not playing", false, paused, midday, "default"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pick(t, c.rules(tt.debug), tt.state, tt.now).Name; got != tt.want {
				t.Fatalf("got rotation %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMediaRotation(t *testing.T) {
	c := testCatalogue(t)
	s := emptyState()
	s.Media = clockstate.Fixed(hamediaplayer.Snapshot{Players: []hamediaplayer.MediaPlayerState{{State: "playing"}}})

	r := pick(t, c.rules(false), s, midday)

	want := []Slot{{c.today, 5 * time.Second}, {c.nowPlaying, 10 * time.Second}}
	if len(r.Slots) != len(want) {
		t.Fatalf("got %d slots, want %d", len(r.Slots), len(want))
	}
	for i := range want {
		if r.Slots[i] != want[i] {
			t.Fatalf("slot %d: got %+v, want %+v", i, r.Slots[i], want[i])
		}
	}
}

func TestDefaultRotationFollowsAreas(t *testing.T) {
	c := testCatalogue(t)
	s := emptyState()

	before := len(pick(t, c.rules(false), s, midday).Slots)

	s.Sensors = clockstate.Fixed(hasensors.Snapshot{Areas: []hasensors.AreaSensors{{Area: "Kitchen"}, {Area: "Office"}}})
	r := pick(t, c.rules(false), s, midday)

	if got := len(r.Slots) - before; got != 2 {
		t.Fatalf("got %d area slots, want 2", got)
	}
	kitchen := slot(r, pages.NewArea(c.painter, "Kitchen"))
	if !kitchen.Page.CanDraw(s, midday) {
		t.Fatal("Kitchen area page should be drawable")
	}
}

func slot(r Rotation, p pages.Page) Slot {
	for _, sl := range r.Slots {
		if sl.Page == p {
			return sl
		}
	}
	panic("page not in rotation")
}
