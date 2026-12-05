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

func (pg NowPlaying) Draw(c *image.RGBA, s *State, f Frame) error {
	player, ok := playingPlayer(s)
	if !ok {
		return nil
	}

	w := c.Bounds().Dx()

	pg.p.Text(c, image.Point{X: 0, Y: 5}, ">>", nowPlayingTitle)
	pg.p.ScrollText(c, image.Point{X: 8, Y: 5}, w-8, player.FriendlyName, nowPlayingTitle, f.Elapsed)

	if player.MediaArtist != "" {
		pg.p.ScrollText(c, image.Point{X: 0, Y: 12}, w, player.MediaArtist, mediaGradient.Color(0), f.Elapsed)
	}
	if player.MediaTitle != "" {
		pg.p.ScrollText(c, image.Point{X: 0, Y: 19}, w, player.MediaTitle, mediaGradient.Color(1), f.Elapsed)
	}
	if player.MediaAlbum != "" {
		pg.p.ScrollText(c, image.Point{X: 0, Y: 25}, w, player.MediaAlbum, mediaGradient.Color(2), f.Elapsed)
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
