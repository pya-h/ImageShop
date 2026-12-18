package main

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

func TestSaveAndLoadPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.png")
	src := makeImg(2, 2, red, blue)
	if err := saveImage(path, src); err != nil {
		t.Fatalf("saveImage: %v", err)
	}
	got, err := loadImage(path)
	if err != nil {
		t.Fatalf("loadImage: %v", err)
	}
	if got.Bounds() != src.Bounds() {
		t.Fatalf("bounds: got %v, want %v", got.Bounds(), src.Bounds())
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got.RGBAAt(x, y) != src.RGBAAt(x, y) {
				t.Errorf("pixel (%d,%d): got %v, want %v", x, y, got.RGBAAt(x, y), src.RGBAAt(x, y))
			}
		}
	}
}

func TestSaveUnknownExtensionFallsBackToPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.bin")
	if err := saveImage(path, makeImg(2, 2, red)); err != nil {
		t.Fatalf("saveImage: %v", err)
	}
	if _, err := loadImage(path); err != nil {
		t.Fatalf("loadImage fallback PNG: %v", err)
	}
}

func TestSaveJPEG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.jpg")
	src := makeImg(4, 4, red)
	if err := saveImage(path, src); err != nil {
		t.Fatalf("saveImage: %v", err)
	}
	got, err := loadImage(path)
	if err != nil {
		t.Fatalf("loadImage: %v", err)
	}
	if got.Bounds().Dx() != 4 || got.Bounds().Dy() != 4 {
		t.Fatalf("bounds: got %v, want 4x4", got.Bounds())
	}
	if c := got.RGBAAt(0, 0); c.R < 200 || c.A != 255 {
		t.Errorf("JPEG red pixel: got %v", c)
	}
}

func TestFlattenAlpha(t *testing.T) {
	opaque := makeImg(1, 1, red)
	if flattenAlpha(opaque) != opaque {
		t.Error("opaque image should be returned without copying")
	}

	transparent := image.NewRGBA(image.Rect(0, 0, 1, 1))
	transparent.SetRGBA(0, 0, color.RGBA{255, 0, 0, 128})
	flat := flattenAlpha(transparent)
	if flat.RGBAAt(0, 0) != (color.RGBA{255, 127, 127, 255}) {
		t.Errorf("flattenAlpha: got %v, want (255, 127, 127, 255)", flat.RGBAAt(0, 0))
	}
}

func TestLoadRejectsMissingFile(t *testing.T) {
	if _, err := loadImage(filepath.Join(t.TempDir(), "missing.png")); err == nil {
		t.Error("loadImage should fail for a missing file")
	}
}
