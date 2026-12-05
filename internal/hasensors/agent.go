package hasensors

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/g-wilson/led/internal/clockstate"
	"github.com/g-wilson/led/internal/homeassistant"
)

// AreaSensors represents an area and the current state of its sensors.
type AreaSensors struct {
	Area    string
	Sensors []SensorState
}

// Measurement represents a single key/value/unit tuple from a sensor.
type Measurement struct {
	Key   string
	Value string
	Unit  string
}

// SensorState represents the current state of a single HA sensor.
type SensorState struct {
	EntityID     string
	Name         string
	State        string
	Unit         string
	Attributes   map[string]string
	Measurements []Measurement
	LastUpdated  string
}

const (
	refreshInterval      = 1 * time.Minute
	areaRefreshInterval  = 60 * time.Minute
	fetchAreasTimeout    = 15 * time.Second
	populateCacheTimeout = 30 * time.Second
)

// StateProvider abstracts the Home Assistant API client.
type StateProvider interface {
	GetState(ctx context.Context, entityID string) (homeassistant.StateResponse, error)
	RunTemplateAreaSensors(ctx context.Context) ([]homeassistant.AreaSensorsResponse, error)
}

// Snapshot holds every area that contains a configured sensor, in HA order.
type Snapshot struct {
	Areas []AreaSensors
}

// AreaNames returns the names of all areas in the snapshot.
func (s Snapshot) AreaNames() []string {
	names := make([]string, 0, len(s.Areas))
	for _, a := range s.Areas {
		names = append(names, a.Area)
	}
	return names
}

// Area returns the named area and its sensors.
func (s Snapshot) Area(name string) (AreaSensors, bool) {
	for _, a := range s.Areas {
		if a.Area == name {
			return a, true
		}
	}
	return AreaSensors{}, false
}

// Agent polls configured HA sensors and publishes them grouped by area. Its
// fields other than store are only touched by the polling goroutine.
type Agent struct {
	client    StateProvider
	entityIDs []string
	store     clockstate.Store[Snapshot]

	areas   []homeassistant.AreaSensorsResponse
	sensors map[string]SensorState
}

// New creates an Agent and starts polling in the background. Area groupings
// are retried every poll until the first success, then refreshed hourly.
// Snapshot reports false until areas are known.
func New(ctx context.Context, client StateProvider, entityIDs []string) (*Agent, error) {
	if len(entityIDs) == 0 {
		return nil, fmt.Errorf("at least one entity ID is required")
	}

	a := &Agent{
		client:    client,
		entityIDs: entityIDs,
		sensors:   make(map[string]SensorState),
	}

	go a.run(ctx)

	return a, nil
}

// Snapshot returns the latest sensors grouped by area, or false before areas are known.
func (a *Agent) Snapshot() (Snapshot, bool) {
	return a.store.Snapshot()
}

func (a *Agent) run(ctx context.Context) {
	var areasFetchedAt time.Time

	for {
		if areasFetchedAt.IsZero() || time.Since(areasFetchedAt) >= areaRefreshInterval {
			if a.fetchAreas(ctx) {
				areasFetchedAt = time.Now()
			}
		}

		if !areasFetchedAt.IsZero() {
			a.populateCache(ctx)
			a.publish()
		}

		timer := time.NewTimer(refreshInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (a *Agent) populateCache(ctx context.Context) {
	log.Println("fetching HA sensors")

	ctx, cancel := context.WithTimeout(ctx, populateCacheTimeout)
	defer cancel()

	for _, ag := range a.areas {
		for _, entityID := range ag.Entities {
			resp, err := a.client.GetState(ctx, entityID)
			if err != nil {
				log.Printf("error fetching HA sensor %s: %v", entityID, err)
				continue
			}
			a.sensors[entityID] = toDomain(entityID, resp)
		}
	}
}

func (a *Agent) publish() {
	areas := make([]AreaSensors, 0, len(a.areas))
	for _, ag := range a.areas {
		as := AreaSensors{
			Area:    ag.Area,
			Sensors: make([]SensorState, 0, len(ag.Entities)),
		}
		for _, eid := range ag.Entities {
			if s, ok := a.sensors[eid]; ok {
				as.Sensors = append(as.Sensors, s)
			}
		}
		areas = append(areas, as)
	}

	a.store.Set(Snapshot{Areas: areas})
}

// fetchAreas refreshes area groupings from the full configured entity list,
// so sensors missing from an area at one fetch are picked up at the next.
func (a *Agent) fetchAreas(ctx context.Context) bool {
	log.Println("fetching HA area groupings")

	ctx, cancel := context.WithTimeout(ctx, fetchAreasTimeout)
	defer cancel()

	allAreas, err := a.client.RunTemplateAreaSensors(ctx)
	if err != nil {
		log.Printf("error fetching HA areas: %v", err)
		return false
	}

	configured := make(map[string]bool, len(a.entityIDs))
	for _, id := range a.entityIDs {
		configured[id] = true
	}

	assigned := make(map[string]bool)
	var filtered []homeassistant.AreaSensorsResponse

	for _, ag := range allAreas {
		var matched []string
		for _, eid := range ag.Entities {
			if configured[eid] {
				matched = append(matched, eid)
				assigned[eid] = true
			}
		}
		if len(matched) > 0 {
			filtered = append(filtered, homeassistant.AreaSensorsResponse{
				Area:     ag.Area,
				Entities: matched,
			})
		}
	}

	for _, id := range a.entityIDs {
		if !assigned[id] {
			log.Printf("HA sensor %s not found in any area, skipping until next area refresh", id)
		}
	}

	a.areas = filtered

	return true
}

// metaAttributes are attribute keys that are excluded from the Measurements
// and Attributes fields since they are represented by dedicated SensorState fields.
var metaAttributes = map[string]bool{
	"friendly_name":       true,
	"unit_of_measurement": true,
	"icon":                true,
	"device_class":        true,
	"state_class":         true,
	"entity_picture":      true,
}

func toDomain(entityID string, resp homeassistant.StateResponse) SensorState {
	name := entityID
	if fn, ok := resp.Attributes["friendly_name"].(string); ok {
		name = fn
	}

	unit := ""
	if u, ok := resp.Attributes["unit_of_measurement"].(string); ok {
		unit = u
	}

	// Primary measurement key: the portion after the dot in the entity ID
	primaryKey := entityID
	if parts := strings.SplitN(entityID, ".", 2); len(parts) == 2 {
		primaryKey = parts[1]
	}

	measurements := []Measurement{
		{Key: primaryKey, Value: resp.State, Unit: unit},
	}

	attrs := make(map[string]string)

	for k, v := range resp.Attributes {
		if metaAttributes[k] {
			continue
		}

		strVal := fmt.Sprintf("%v", v)
		attrs[k] = strVal

		measurements = append(measurements, Measurement{
			Key:   k,
			Value: strVal,
		})
	}

	return SensorState{
		EntityID:     entityID,
		Name:         name,
		State:        resp.State,
		Unit:         unit,
		Attributes:   attrs,
		Measurements: measurements,
		LastUpdated:  resp.LastUpdated,
	}
}
