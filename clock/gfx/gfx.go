// Package gfx holds the drawing helpers shared by the clock and its pages.
package gfx

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"

	"github.com/toelsiba/fopix"
)

//go:embed fonts/tom-thumb-new.json
var fontSource []byte

// Painter draws text in the clock's font. It is not safe for concurrent use;
// all drawing happens on the framestreamer goroutine.
type Painter struct {
	font *fopix.Drawer
}

// New loads the embedded font and returns a Painter.
func New() (*Painter, error) {
	fontInfo := fopix.FontInfo{}
	if err := json.Unmarshal(fontSource, &fontInfo); err != nil {
		return nil, fmt.Errorf("error loading font info file: %w", err)
	}

	font, err := fopix.NewDrawer(fontInfo)
	if err != nil {
		return nil, fmt.Errorf("error creating font drawer: %w", err)
	}
	font.SetScale(1)

	return &Painter{font: font}, nil
}

// Text draws s at pos in colour col.
func (p *Painter) Text(c *image.RGBA, pos image.Point, s string, col color.RGBA) {
	p.font.SetColor(col)
	p.font.DrawText(c, pos, s)
}
