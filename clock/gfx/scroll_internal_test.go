package gfx

import (
	"image"
	"image/color"
	"testing"
	"time"
)

func TestScrollOffset(t *testing.T) {
	// 16px overflow scrolls for 2s, so one cycle is 1s pause + 2s scroll + 1s pause.
	tests := []struct {
		overflow int
		elapsed  time.Duration
		want     int
	}{
		{0, 3 * time.Second, 0},
		{-5, 3 * time.Second, 0},
		{16, 0, 0},
		{16, 999 * time.Millisecond, 0},
		{16, 1 * time.Second, 0},
		{16, 1500 * time.Millisecond, 4},
		{16, 2 * time.Second, 8},
		{16, 3 * time.Second, 16},
		{16, 3999 * time.Millisecond, 16},
		{16, 4 * time.Second, 0}, // loops back to the start
		{16, 6 * time.Second, 8},
	}

	for _, tt := range tests {
		if got := scrollOffset(tt.overflow, tt.elapsed); got != tt.want {
			t.Errorf("scrollOffset(%d, %s) = %d, want %d", tt.overflow, tt.elapsed, got, tt.want)
		}
	}
}

func TestScrollTextClipsToBox(t *testing.T) {
	p, err := New()
	if err != nil {
		t.Fatal(err)
	}

	c := image.NewRGBA(image.Rect(0, 0, 64, 32))
	p.ScrollText(c, image.Point{X: 8, Y: 0}, 16, "a long piece of text", color.RGBA{255, 255, 255, 255}, 0)

	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			if (x < 8 || x >= 24) && c.RGBAAt(x, y).A != 0 {
				t.Fatalf("pixel drawn outside the box at (%d, %d)", x, y)
			}
		}
	}
}
