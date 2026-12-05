package clock_test

import (
	"image"
	"testing"
	"time"

	"github.com/g-wilson/led/clock"
	"github.com/g-wilson/led/clock/pages"
)

type stubPage struct {
	name    string
	canDraw *bool
}

func page(name string) stubPage {
	yes := true
	return stubPage{name: name, canDraw: &yes}
}

func (p stubPage) CanDraw(*pages.State, time.Time) bool              { return *p.canDraw }
func (p stubPage) Draw(*image.RGBA, *pages.State, pages.Frame) error { return nil }

func rotation(name string, slots ...clock.Slot) clock.Rule {
	return func(*pages.State, time.Time) (clock.Rotation, bool) {
		return clock.Rotation{Name: name, Slots: slots}, true
	}
}

func when(cond *bool, rule clock.Rule) clock.Rule {
	return func(s *pages.State, now time.Time) (clock.Rotation, bool) {
		if !*cond {
			return clock.Rotation{}, false
		}
		return rule(s, now)
	}
}

func slot(p pages.Page, d time.Duration) clock.Slot {
	return clock.Slot{Page: p, Duration: d}
}

type step struct {
	at   time.Duration
	want string // "" means no page
}

func expect(t *testing.T, s *clock.Scheduler, t0 time.Time, steps ...step) {
	t.Helper()
	for _, st := range steps {
		got := ""
		if p, _, _ := s.Current(t0.Add(st.at)); p != nil {
			got = p.(stubPage).name
		}
		if got != st.want {
			t.Fatalf("at +%s: got page %q, want %q", st.at, got, st.want)
		}
	}
}

var t0 = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func TestSchedulerCyclesThroughSlots(t *testing.T) {
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		rotation("default", slot(page("a"), 5*time.Second), slot(page("b"), 10*time.Second)),
	})

	expect(t, s, t0,
		step{0, "a"},
		step{4 * time.Second, "a"},
		step{5 * time.Second, "b"},
		step{14 * time.Second, "b"},
		step{15 * time.Second, "a"},
	)
}

func TestSchedulerSwitchesRotationAtSlotBoundary(t *testing.T) {
	playing := false
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		when(&playing, rotation("media", slot(page("today"), 5*time.Second), slot(page("playing"), 10*time.Second))),
		rotation("default", slot(page("d1"), 5*time.Second), slot(page("d2"), 5*time.Second), slot(page("d3"), 5*time.Second)),
	})

	expect(t, s, t0, step{0, "d1"}, step{5 * time.Second, "d2"})

	playing = true
	expect(t, s, t0,
		step{7 * time.Second, "d2"}, // finishes the page on screen
		step{10 * time.Second, "today"},
		step{15 * time.Second, "playing"},
	)

	playing = false
	expect(t, s, t0,
		step{20 * time.Second, "playing"},
		step{25 * time.Second, "d1"}, // default restarts from the top
		step{30 * time.Second, "d2"},
	)
}

func TestSchedulerSkipsPagesThatCannotDraw(t *testing.T) {
	no := false
	skipped := stubPage{name: "skipped", canDraw: &no}
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		rotation("default", slot(skipped, 5*time.Second), slot(page("b"), 5*time.Second), slot(skipped, 5*time.Second)),
	})

	expect(t, s, t0,
		step{0, "b"},
		step{5 * time.Second, "b"},
		step{10 * time.Second, "b"},
	)
}

func TestSchedulerAllSkippedShowsNoPageAndRetries(t *testing.T) {
	ready := false
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		rotation("default", slot(stubPage{name: "a", canDraw: &ready}, 5*time.Second)),
	})

	p, _, blank := s.Current(t0)
	if p != nil || blank {
		t.Fatalf("got (%v, %v), want (nil, false)", p, blank)
	}

	ready = true
	expect(t, s, t0,
		step{500 * time.Millisecond, ""}, // waits out the retry interval
		step{time.Second, "a"},
	)
}

func TestSchedulerBlankRotation(t *testing.T) {
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		func(*pages.State, time.Time) (clock.Rotation, bool) {
			return clock.Rotation{Name: "overnight", Blank: true}, true
		},
	})

	p, _, blank := s.Current(t0)
	if p != nil || !blank {
		t.Fatalf("got (%v, %v), want (nil, true)", p, blank)
	}
}

func TestSchedulerWrapsWhenSlotListShrinks(t *testing.T) {
	slots := []clock.Slot{slot(page("a"), time.Second), slot(page("b"), time.Second), slot(page("c"), time.Second)}
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		func(*pages.State, time.Time) (clock.Rotation, bool) {
			return clock.Rotation{Name: "default", Slots: slots}, true
		},
	})

	expect(t, s, t0, step{0, "a"}, step{time.Second, "b"}, step{2 * time.Second, "c"})

	slots = slots[:2]
	expect(t, s, t0, step{3 * time.Second, "b"})
}

func TestSchedulerReportsWhenSlotStarted(t *testing.T) {
	s := clock.NewScheduler(&pages.State{}, []clock.Rule{
		rotation("default", slot(page("a"), 5*time.Second), slot(page("b"), 5*time.Second)),
	})

	for _, tt := range []struct {
		at, want time.Duration
	}{
		{0, 0},
		{3 * time.Second, 0},
		{6 * time.Second, 6 * time.Second}, // b came on at the first frame after a ended
		{9 * time.Second, 6 * time.Second},
	} {
		if _, started, _ := s.Current(t0.Add(tt.at)); !started.Equal(t0.Add(tt.want)) {
			t.Fatalf("at +%s: started at +%s, want +%s", tt.at, started.Sub(t0), tt.want)
		}
	}
}
