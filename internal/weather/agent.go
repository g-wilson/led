package weather

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/g-wilson/led/internal/clockstate"
)

const populateCacheTimeout = 15 * time.Second

type DayWeather struct {
	TemperatureHigh float32
	TemperatureLow  float32
	SunriseTime     time.Time
	SunsetTime      time.Time
	MoonriseTime    time.Time
	MoonsetTime     time.Time
	Rainy           bool
	Windy           bool
	Cloudy          bool
	Snowy           bool
	Humidity        float32
}

type TwoDayWeather struct {
	Today    DayWeather
	Tomorrow DayWeather
}

type DayWeatherProvider interface {
	GetTwoDayWeatherAtLocation(ctx context.Context, lat, lon string) (TwoDayWeather, error)
}

type Agent struct {
	client  DayWeatherProvider
	options AgentOptions
	store   clockstate.Store[TwoDayWeather]
}

type AgentOptions struct {
	Latitude  string
	Longitude string
	Refresh   int
}

// New creates an Agent and starts polling in the background. The first fetch
// happens immediately; Snapshot reports false until it succeeds.
func New(ctx context.Context, client DayWeatherProvider, options AgentOptions) *Agent {
	a := &Agent{
		client:  client,
		options: options,
	}

	go a.run(ctx)

	return a
}

// Snapshot returns the latest forecast, or false before the first successful fetch.
func (a *Agent) Snapshot() (TwoDayWeather, bool) {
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
	log.Println("fetching weather")

	ctx, cancel := context.WithTimeout(ctx, populateCacheTimeout)
	defer cancel()

	dw, err := a.client.GetTwoDayWeatherAtLocation(ctx, a.options.Latitude, a.options.Longitude)
	if err != nil {
		log.Println(fmt.Errorf("error fetching weather: %w", err))
		return
	}

	a.store.Set(dw)
}
