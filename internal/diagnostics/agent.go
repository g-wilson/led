package diagnostics

import (
	"context"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/g-wilson/led/internal/clockstate"
)

const (
	pingInterval = 2 * time.Minute
	staleAfter   = 5 * time.Minute

	pingGreenMax  = 50 * time.Millisecond
	pingYellowMax = 100 * time.Millisecond
	pingOrangeMax = 200 * time.Millisecond
)

var (
	pingAddress = "8.8.8.8:53"
	pingTimeout = 2 * time.Second
	pingNetwork = "tcp"
)

type PingLevel int

const (
	PingLevelGreen PingLevel = iota
	PingLevelYellow
	PingLevelOrange
	PingLevelRed
)

type Status struct {
	LastHealthyAt time.Time
	LastPing      time.Duration
	LastPingOk    bool
	LastCheckedAt time.Time
}

func (s Status) PingLevel() PingLevel {
	if s.LastPing <= 0 {
		return PingLevelRed
	}
	if s.LastPing <= pingGreenMax {
		return PingLevelGreen
	}
	if s.LastPing <= pingYellowMax {
		return PingLevelYellow
	}
	if s.LastPing <= pingOrangeMax {
		return PingLevelOrange
	}
	return PingLevelRed
}

func (s Status) IsStale(now time.Time) bool {
	if s.LastHealthyAt.IsZero() {
		return true
	}

	return now.Sub(s.LastHealthyAt) > staleAfter
}

// Unhealthy reports whether connectivity looks poor enough to be worth showing.
func (s Status) Unhealthy(now time.Time) bool {
	return !s.LastPingOk || s.IsStale(now) || s.PingLevel() == PingLevelRed
}

type Agent struct {
	store clockstate.Store[Status]
}

// New creates an Agent and starts checking connectivity in the background.
// Snapshot reports false until the first check completes.
func New(ctx context.Context) *Agent {
	a := &Agent{}

	go a.run(ctx)

	return a
}

// Snapshot returns the latest connectivity status, or false before the first check.
func (a *Agent) Snapshot() (Status, bool) {
	return a.store.Snapshot()
}

func (a *Agent) run(ctx context.Context) {
	a.checkOnce(ctx)

	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.checkOnce(ctx)
		}
	}
}

func (a *Agent) checkOnce(ctx context.Context) {
	start := time.Now()
	dialer := net.Dialer{Timeout: pingTimeout}
	conn, err := dialer.DialContext(ctx, pingNetwork, pingAddress)
	elapsed := time.Since(start)

	prev, _ := a.store.Snapshot()
	next := Status{
		LastHealthyAt: prev.LastHealthyAt,
		LastCheckedAt: time.Now(),
	}

	if err != nil {
		log.Println(fmt.Errorf("diagnostics ping failed: %w", err))
		a.store.Set(next)
		return
	}
	_ = conn.Close()

	next.LastPingOk = true
	next.LastPing = elapsed
	next.LastHealthyAt = next.LastCheckedAt
	a.store.Set(next)
}
