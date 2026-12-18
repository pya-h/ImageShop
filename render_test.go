package main

import (
	"strings"
	"testing"

	"github.com/muesli/termenv"
)

func newTestPreview(profile termenv.Profile) *preview {
	return &preview{
		profile: profile,
		palette: buildXtermPalette(),
		near256: map[uint32]int{},
	}
}

func TestRenderTrueColor(t *testing.T) {
	img := makeImg(8, 6, red, green, blue, white)
	p := newTestPreview(termenv.TrueColor)

	out, cols, rows := p.render(img, 100, 100)
	if cols == 0 || rows == 0 {
		t.Fatal("render returned zero size")
	}
	if cols != 8 {
		t.Errorf("cols: got %d, want 8 (no upscaling)", cols)
	}
	if !strings.Contains(out, halfBlock) {
		t.Error("expected half-block glyphs in output")
	}
	if !strings.Contains(out, "\x1b[38;2;") || !strings.Contains(out, "\x1b[48;2;") {
		t.Error("expected truecolor SGR escapes")
	}
	if !strings.HasSuffix(strings.TrimRight(out, "\n"), "\x1b[0m") {
		t.Error("expected reset escape at end of rows")
	}

	out2, _, _ := p.render(img, 100, 100)
	if out2 != out {
		t.Error("cache mismatch on repeat render")
	}
	out3, cols3, _ := p.render(img, 4, 100)
	if out3 == out || cols3 == cols {
		t.Error("expected re-render at a different size")
	}
}

func TestRender256(t *testing.T) {
	img := makeImg(8, 6, red, green, blue)
	p := newTestPreview(termenv.ANSI256)
	out, _, _ := p.render(img, 100, 100)
	if !strings.Contains(out, "\x1b[38;5;") {
		t.Error("expected 256-colour SGR escapes")
	}
}

func TestRenderASCII(t *testing.T) {
	img := makeImg(8, 6, black, white)
	p := newTestPreview(termenv.Ascii)
	out, cols, rows := p.render(img, 100, 100)
	if strings.Contains(out, "\x1b") {
		t.Error("ASCII mode must not emit escapes")
	}
	if cols != 8 || rows != 6 {
		t.Errorf("ASCII dims: got %dx%d, want 8x6", cols, rows)
	}
	if !strings.ContainsRune(out, ' ') || !strings.ContainsRune(out, '@') {
		t.Errorf("expected both dark and light ramp chars, got:\n%s", out)
	}
}

func TestRenderFits(t *testing.T) {
	img := makeImg(200, 100, red)
	p := newTestPreview(termenv.TrueColor)
	_, cols, rows := p.render(img, 50, 20)
	if cols > 50 || rows > 20 {
		t.Errorf("render overflowed the box: %dx%d in 50x20", cols, rows)
	}
	if cols != 50 {
		t.Errorf("cols: got %d, want 50", cols)
	}
}

func TestFitSize(t *testing.T) {
	b := makeImg(10, 10, red).Bounds()
	if w, h := fitSize(b, 100, 100); w != 10 || h != 10 {
		t.Errorf("fitSize should not upscale: got %dx%d", w, h)
	}
	if w, h := fitSize(b, 5, 100); w != 5 || h != 5 {
		t.Errorf("fitSize aspect: got %dx%d, want 5x5", w, h)
	}
}

func TestNearest256(t *testing.T) {
	p := newTestPreview(termenv.ANSI256)
	if idx := p.nearest256(red); idx < 0 || idx > 255 {
		t.Errorf("nearest256(red): %d out of range", idx)
	}
	if idx := p.nearest256(white); idx != 15 {
		t.Errorf("nearest256(white): got %d, want 15", idx)
	}
	if p.nearest256(red) != p.nearest256(red) {
		t.Error("nearest256 not stable")
	}
}

func TestBoxAvg(t *testing.T) {
	img := makeImg(2, 2, red)
	c := boxAvg(img, 0, 0, 2, 2)
	if c.R != 255 || c.G != 0 || c.B != 0 {
		t.Errorf("boxAvg: got %v", c)
	}
}
