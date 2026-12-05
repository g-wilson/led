package hamediaplayer

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/g-wilson/led/internal/clockstate"
	"github.com/g-wilson/led/internal/homeassistant"
)

// MediaPlayerState represents the current state of a single HA media player entity.
type MediaPlayerState struct {
	EntityID     string
	FriendlyName string
	State        string // "playing", "paused", "idle", "off", "unavailable"
	ContentType  string // "music", "tvshow", "movie", ""
	MediaTitle   string
	MediaArtist  string
	MediaAlbum   string
}

// IsPlaying reports whether the player is actively playing media.
func (m MediaPlayerState) IsPlaying() bool {
	return m.State == "playing"
}

const (
	// refreshIntervalPlaying is the polling interval when at least one player is active.
	refreshIntervalPlaying = 10 * time.Second
	// refreshIntervalIdle is the polling interval when nothing is playing.
	refreshIntervalIdle  = 60 * time.Second
	populateCacheTimeout = 20 * time.Second
)

// StateProvider abstracts the Home Assistant API client.
type StateProvider interface {
	GetState(ctx context.Context, entityID string) (homeassistant.StateResponse, error)
}

// Snapshot holds the latest state of every configured player, in config order.
type Snapshot struct {
	Players []MediaPlayerState
}

// Playing returns the first player, in config order, that is actively playing.
func (s Snapshot) Playing() (MediaPlayerState, bool) {
	for _, p := range s.Players {
		if p.IsPlaying() {
			return p, true
		}
	}
	return MediaPlayerState{}, false
}

// Agent polls a set of HA media player entities and publishes their state.
type Agent struct {
	client    StateProvider
	entityIDs []string
	store     clockstate.Store[Snapshot]
}

// New creates an Agent and starts polling in the background. Polling is
// adaptive: faster while something is playing, slower when idle.
func New(ctx context.Context, client StateProvider, entityIDs []string) (*Agent, error) {
	if len(entityIDs) == 0 {
		return nil, fmt.Errorf("at least one entity ID is required")
	}

	a := &Agent{
		client:    client,
		entityIDs: entityIDs,
	}

	go a.run(ctx)

	return a, nil
}

// Snapshot returns the latest player states, or false before the first poll.
func (a *Agent) Snapshot() (Snapshot, bool) {
	return a.store.Snapshot()
}

func (a *Agent) run(ctx context.Context) {
	for {
		a.refresh(ctx)

		interval := refreshIntervalIdle
		if s, ok := a.store.Snapshot(); ok {
			if _, playing := s.Playing(); playing {
				interval = refreshIntervalPlaying
			}
		}

		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (a *Agent) refresh(ctx context.Context) {
	log.Println("fetching HA media players")

	ctx, cancel := context.WithTimeout(ctx, populateCacheTimeout)
	defer cancel()

	prev, _ := a.store.Snapshot()
	prevByID := make(map[string]MediaPlayerState, len(prev.Players))
	for _, p := range prev.Players {
		prevByID[p.EntityID] = p
	}

	players := make([]MediaPlayerState, 0, len(a.entityIDs))
	for _, entityID := range a.entityIDs {
		resp, err := a.client.GetState(ctx, entityID)
		if err != nil {
			log.Printf("error fetching HA media player %s: %v", entityID, err)
			if p, ok := prevByID[entityID]; ok {
				players = append(players, p)
			}
			continue
		}
		players = append(players, toDomain(entityID, resp))
	}

	a.store.Set(Snapshot{Players: players})
}

func toDomain(entityID string, resp homeassistant.StateResponse) MediaPlayerState {
	strAttr := func(key string) string {
		v, _ := resp.Attributes[key].(string)
		return v
	}

	return MediaPlayerState{
		EntityID:     entityID,
		State:        resp.State,
		FriendlyName: strAttr("friendly_name"),
		ContentType:  strAttr("media_content_type"),
		MediaTitle:   strAttr("media_title"),
		MediaArtist:  strAttr("media_artist"),
		MediaAlbum:   strAttr("media_album_name"),
	}
}
