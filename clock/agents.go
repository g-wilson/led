package clock

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/g-wilson/led/clock/pages"
	"github.com/g-wilson/led/config"
	"github.com/g-wilson/led/internal/airmatters"
	"github.com/g-wilson/led/internal/calendar"
	"github.com/g-wilson/led/internal/clockstate"
	"github.com/g-wilson/led/internal/diagnostics"
	"github.com/g-wilson/led/internal/hamediaplayer"
	"github.com/g-wilson/led/internal/hasensors"
	"github.com/g-wilson/led/internal/homeassistant"
	"github.com/g-wilson/led/internal/tomorrowio"
	"github.com/g-wilson/led/internal/weather"
)

// startAgents starts every configured agent and returns the state view over
// them. Unconfigured agents get Missing sources, so their pages always skip.
func startAgents(ctx context.Context, cfg *config.Settings, location *time.Location) (*pages.State, error) {
	events, err := calendar.Load(cfg.CalendarFiles)
	if err != nil {
		return nil, fmt.Errorf("error loading calendar: %w", err)
	}

	st := &pages.State{
		Weather:     clockstate.Missing[weather.TwoDayWeather](),
		Diagnostics: diagnostics.New(ctx),
		Sensors:     clockstate.Missing[hasensors.Snapshot](),
		Media:       clockstate.Missing[hamediaplayer.Snapshot](),
		AirQuality:  clockstate.Missing[airmatters.AirCondition](),
		Calendar:    clockstate.Fixed(events),
		Location:    location,
	}

	if cfg.TomorrowIOAPIKey != "" {
		st.Weather = weather.New(ctx, tomorrowio.New(cfg.TomorrowIOAPIKey, nil), weather.AgentOptions{
			Refresh:   cfg.WeatherRefresh,
			Latitude:  cfg.WeatherLatitude,
			Longitude: cfg.WeatherLongitude,
		})
	}

	if cfg.AirMattersAPIKey != "" {
		st.AirQuality = airmatters.NewAgent(ctx, airmatters.New(cfg.AirMattersAPIKey, nil), airmatters.AgentOptions{
			Latitude:  cfg.WeatherLatitude,
			Longitude: cfg.WeatherLongitude,
			Refresh:   cfg.AirMattersRefresh,
		})
	}

	if cfg.HAURL != "" && cfg.HAToken != "" {
		haClient := homeassistant.New(cfg.HAURL, cfg.HAToken, nil)

		if len(cfg.HASensors) > 0 {
			if a, err := hasensors.New(ctx, haClient, cfg.HASensors); err != nil {
				log.Printf("sensors agent unavailable: %v", err)
			} else {
				st.Sensors = a
			}
		}

		if len(cfg.HAMediaPlayers) > 0 {
			if a, err := hamediaplayer.New(ctx, haClient, cfg.HAMediaPlayers); err != nil {
				log.Printf("media player agent unavailable: %v", err)
			} else {
				st.Media = a
			}
		}
	}

	return st, nil
}
