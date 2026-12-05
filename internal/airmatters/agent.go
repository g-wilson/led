package airmatters

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/g-wilson/led/internal/clockstate"
)

const fetchTimeout = 15 * time.Second

type Agent struct {
	client  *Client
	options AgentOptions
	store   clockstate.Store[AirCondition]
}

type AgentOptions struct {
	Latitude  string
	Longitude string
	Refresh   int
}

// NewAgent creates an Agent and starts polling in the background. The first
// fetch happens immediately; Snapshot reports false until it succeeds.
func NewAgent(ctx context.Context, client *Client, options AgentOptions) *Agent {
	a := &Agent{
		client:  client,
		options: options,
	}

	go a.run(ctx)

	return a
}

// Snapshot returns the latest air quality reading, or false before the first successful fetch.
func (a *Agent) Snapshot() (AirCondition, bool) {
	return a.store.Snapshot()
}

func (a *Agent) run(ctx context.Context) {
	a.refresh(ctx)

	ticker := time.NewTicker(time.Duration(a.options.Refresh) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.refresh(ctx)
		}
	}
}

func (a *Agent) refresh(ctx context.Context) {
	log.Println("fetching air quality")

	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()

	data, err := a.client.GetNearbyAirCondition(ctx, a.options.Latitude, a.options.Longitude)
	if err != nil {
		log.Println(fmt.Errorf("error fetching air quality: %w", err))
		return
	}

	a.store.Set(data)
}
