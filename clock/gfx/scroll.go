package gfx

import (
	"image"
	"image/color"
	"time"
)

const (
	// scrollSpeed is in pixels per second; at 8fps this moves one pixel per frame.
	scrollSpeed = 8
	scrollPause = time.Second
)

// ScrollText draws s clipped to a box width pixels wide starting at pos. Text
// that fits is drawn still. Longer text pauses, scrolls until its end is
// visible, pauses again, then starts over. elapsed is the time since the page
// came on screen, so the same moment always draws the same frame.
func (p *Painter) ScrollText(c *image.RGBA, pos image.Point, width int, s string, col color.RGBA, elapsed time.Duration) {
	clip := image.Rect(pos.X, c.Bounds().Min.Y, pos.X+width, c.Bounds().Max.Y).Intersect(c.Bounds())
	dst, ok := c.SubImage(clip).(*image.RGBA)
	if !ok {
		return
	}

	overflow := p.font.TextBounds(s).Dx() - width
	p.Text(dst, image.Point{X: pos.X - scrollOffset(overflow, elapsed), Y: pos.Y}, s, col)
}

func scrollOffset(overflow int, elapsed time.Duration) int {
	if overflow <= 0 {
		return 0
	}

	scroll := time.Duration(overflow) * time.Second / scrollSpeed
	t := elapsed % (scrollPause + scroll + scrollPause)

	switch {
	case t < scrollPause:
		return 0
	case t < scrollPause+scroll:
		return int((t - scrollPause) * scrollSpeed / time.Second)
	default:
		return overflow
	}
}
