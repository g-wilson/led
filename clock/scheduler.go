package clock

import (
	"time"

	"github.com/g-wilson/led/clock/pages"
)

// retryInterval is how long to wait before re-checking rules when the active
// rotation has nothing drawable, including the blank overnight rotation.
const retryInterval = time.Second

// Slot is one page and how long it stays on screen.
type Slot struct {
	Page     pages.Page
	Duration time.Duration
}

// Rotation is an ordered list of slots shown on repeat.
type Rotation struct {
	// Name identifies the rotation; a change of name restarts at the first slot.
	Name  string
	Slots []Slot
	// Blank draws nothing at all, not even the clock line.
	Blank bool
}

// Rule returns a rotation and true if it applies to the current state.
type Rule func(s *pages.State, now time.Time) (Rotation, bool)

// Scheduler decides which page is on screen. It is not safe for concurrent
// use; it is only called from DrawFrame.
type Scheduler struct {
	state *pages.State
	rules []Rule

	rotation Rotation
	index    int // -1 when no slot is active
	started  time.Time
	until    time.Time
}

// NewScheduler returns a Scheduler that checks rules in order; the first match wins.
func NewScheduler(state *pages.State, rules []Rule) *Scheduler {
	return &Scheduler{
		state: state,
		rules: rules,
		index: -1,
	}
}

// Current returns the page to draw at now, or nil if there is none, when
// that page came on screen, and whether the display should be blank.
func (s *Scheduler) Current(now time.Time) (pages.Page, time.Time, bool) {
	if s.until.IsZero() || !now.Before(s.until) {
		s.advance(now)
	}

	if s.index < 0 {
		return nil, s.started, s.rotation.Blank
	}

	return s.rotation.Slots[s.index].Page, s.started, false
}

func (s *Scheduler) advance(now time.Time) {
	next := s.pick(now)

	start := 0
	if next.Name == s.rotation.Name && s.index >= 0 {
		start = s.index + 1
	}
	s.rotation = next

	n := len(next.Slots)
	for i := range n {
		idx := (start + i) % n
		slot := next.Slots[idx]
		if slot.Page.CanDraw(s.state, now) {
			s.index = idx
			s.started = now
			s.until = now.Add(slot.Duration)
			return
		}
	}

	s.index = -1
	s.started = now
	s.until = now.Add(retryInterval)
}

func (s *Scheduler) pick(now time.Time) Rotation {
	for _, rule := range s.rules {
		if r, ok := rule(s.state, now); ok {
			return r
		}
	}
	return Rotation{}
}
