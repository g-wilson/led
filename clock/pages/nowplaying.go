package pages

import (
	"image"
	"image/color"
	"time"

	"github.com/g-wilson/led/clock/gfx"
	"github.com/g-wilson/led/internal/hamediaplayer"
	"github.com/g-wilson/led/internal/huegradient"
)

var mediaGradient = huegradient.Gradient{BaseHue: 160, Step: 75}

var nowPlayingTitle = color.RGBA{215, 0, 88, 255}

// NowPlaying shows the track on the first playing media player.
type NowPlaying struct {
	p *gfx.Painter
}

func NewNowPlaying(p *gfx.Painter) NowPlaying {
	return NowPlaying{p: p}
}

func (pg NowPlaying) CanDraw(s *State, _ time.Time) bool {
	_, ok := playingPlayer(s)
	return ok
}

func (pg NowPlaying) Draw(c *image.RGBA, s *State, _ time.Time) error {
	player, ok := playingPlayer(s)
	if !ok {
		return nil
	}

	pg.p.Text(c, image.Point{X: 0, Y: 5}, ">>"+truncateN(player.FriendlyName, 14), nowPlayingTitle)

	if player.MediaArtist != "" {
		pg.p.Text(c, image.Point{X: 0, Y: 12}, truncateN(player.MediaArtist, 16), mediaGradient.Color(0))
	}
	if player.MediaTitle != "" {
		pg.p.Text(c, image.Point{X: 0, Y: 19}, truncateN(player.MediaTitle, 16), mediaGradient.Color(1))
	}
	if player.MediaAlbum != "" {
		pg.p.Text(c, image.Point{X: 0, Y: 25}, truncateN(player.MediaAlbum, 16), mediaGradient.Color(2))
	}

	return nil
}

func playingPlayer(s *State) (hamediaplayer.MediaPlayerState, bool) {
	snap, ok := s.Media.Snapshot()
	if !ok {
		return hamediaplayer.MediaPlayerState{}, false
	}
	return snap.Playing()
}
