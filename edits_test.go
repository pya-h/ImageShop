package main

import (
	"image"
	"image/color"
	"testing"
)

var (
	red   = color.RGBA{255, 0, 0, 255}
	green = color.RGBA{0, 255, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
	white = color.RGBA{255, 255, 255, 255}
	black = color.RGBA{0, 0, 0, 255}
)

// makeImg fills a w×h image row by row from cols, repeating the last colour.
func makeImg(w, h int, cols ...color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		c := white
		if len(cols) > 0 {
			c = cols[min(i, len(cols)-1)]
		}
		img.Pix[i*4] = c.R
		img.Pix[i*4+1] = c.G
		img.Pix[i*4+2] = c.B
		img.Pix[i*4+3] = c.A
	}
	return img
}

func TestMirrorH(t *testing.T) {
	img := makeImg(2, 1, red, blue)
	got := mirrorH(img)
	if got.At(0, 0) != blue || got.At(1, 0) != red {
		t.Errorf("mirrorH: got %v, %v; want blue, red", got.At(0, 0), got.At(1, 0))
	}
	if img.At(0, 0) != red {
		t.Error("mirrorH mutated the source image")
	}
}

func TestMirrorHIdentity(t *testing.T) {
	img := makeImg(3, 3, red, green, blue)
	got := mirrorH(mirrorH(img))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			if got.At(x, y) != img.At(x, y) {
				t.Fatalf("double mirror changed pixel (%d,%d)", x, y)
			}
		}
	}
}

func TestToGrayscale(t *testing.T) {
	img := makeImg(3, 1, red, white, black)
	got := toGrayscale(img)

	r, _, _, _ := got.At(0, 0).RGBA()
	if r/257 != 76 { // 299*255/1000 = 76
		t.Errorf("red → grey: got %d, want 76", r/257)
	}
	g := got.RGBAAt(0, 0)
	if g.R != g.G || g.G != g.B {
		t.Errorf("grey pixel not neutral: %v", g)
	}
	if got.RGBAAt(1, 0) != white {
		t.Errorf("white should stay white, got %v", got.RGBAAt(1, 0))
	}
	if got.RGBAAt(2, 0) != black {
		t.Errorf("black should stay black, got %v", got.RGBAAt(2, 0))
	}
}

func TestToSepia(t *testing.T) {
	img := makeImg(1, 1, red)
	got := toSepia(img).RGBAAt(0, 0)
	if got.R != 100 || got.G != 88 || got.B != 69 {
		t.Errorf("sepia(red): got %v, want (100, 88, 69)", got)
	}
}

func TestToInverted(t *testing.T) {
	img := makeImg(2, 1, red, white)
	got := toInverted(img)
	if got.RGBAAt(0, 0) != (color.RGBA{0, 255, 255, 255}) {
		t.Errorf("invert(red): got %v", got.RGBAAt(0, 0))
	}
	if got.RGBAAt(1, 0) != black {
		t.Errorf("invert(white): got %v", got.RGBAAt(1, 0))
	}
}

func TestRotateCW(t *testing.T) {
	img := makeImg(2, 1, red, blue)
	got := rotate(img, true)
	b := got.Bounds()
	if b.Dx() != 1 || b.Dy() != 2 {
		t.Fatalf("rotate cw: dims %dx%d, want 1x2", b.Dx(), b.Dy())
	}
	if got.At(0, 0) != red || got.At(0, 1) != blue {
		t.Errorf("rotate cw: got %v / %v, want red on top, blue below",
			got.At(0, 0), got.At(0, 1))
	}
}

func TestRotateCCW(t *testing.T) {
	img := makeImg(2, 1, red, blue)
	got := rotate(img, false)
	if got.At(0, 0) != blue || got.At(0, 1) != red {
		t.Errorf("rotate ccw: got %v / %v, want blue on top, red below",
			got.At(0, 0), got.At(0, 1))
	}
}

func TestRotateRoundTrip(t *testing.T) {
	img := makeImg(4, 3, red, green, blue, white)
	round := rotate(rotate(img, true), false)
	for y := 0; y < 3; y++ {
		for x := 0; x < 4; x++ {
			if round.At(x, y) != img.At(x, y) {
				t.Fatalf("rotate round trip changed pixel (%d,%d)", x, y)
			}
		}
	}
}

func TestCropEdges(t *testing.T) {
	img := makeImg(4, 4)
	got, err := cropEdges(img, 1, 0, 1, 2)
	if err != nil {
		t.Fatalf("cropEdges: %v", err)
	}
	b := got.Bounds()
	if b.Dx() != 2 || b.Dy() != 2 {
		t.Fatalf("cropEdges: dims %dx%d, want 2x2", b.Dx(), b.Dy())
	}
	if _, err := cropEdges(img, 2, 0, 2, 0); err == nil {
		t.Error("cropEdges should reject cutting the whole width")
	}
	if _, err := cropEdges(img, -1, 0, 0, 0); err == nil {
		t.Error("cropEdges should reject negative cuts")
	}
}

func TestCropEdgesKeepsContent(t *testing.T) {
	img := makeImg(3, 1, red, green, blue)
	got, err := cropEdges(img, 1, 0, 1, 0)
	if err != nil {
		t.Fatalf("cropEdges: %v", err)
	}
	if got.At(0, 0) != green {
		t.Errorf("cropEdges: got %v, want green", got.At(0, 0))
	}
}

func TestResizeImage(t *testing.T) {
	img := makeImg(4, 4, red)
	got, err := resizeImage(img, 2, 3)
	if err != nil {
		t.Fatalf("resizeImage: %v", err)
	}
	b := got.Bounds()
	if b.Dx() != 2 || b.Dy() != 3 {
		t.Fatalf("resizeImage: dims %dx%d, want 2x3", b.Dx(), b.Dy())
	}
	if _, err := resizeImage(img, 0, 5); err == nil {
		t.Error("resizeImage should reject zero width")
	}
}

func TestCloneImage(t *testing.T) {
	img := makeImg(2, 2, red)
	clone := cloneImage(img)
	clone.Pix[0] = 0
	if img.Pix[0] != 255 {
		t.Error("cloneImage shares memory with the source")
	}
}
