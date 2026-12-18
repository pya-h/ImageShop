package main

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	_ "image/gif"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp" // decode only; encoding webp isn't supported by x/image
)

const jpegQuality = 92

// loadImage decodes PNG, JPEG, GIF (first frame), BMP, TIFF or WebP into RGBA.
func loadImage(path string) (*image.RGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, fmt.Errorf("cannot decode %q (supported: png, jpg, gif, bmp, tiff, webp)", filepath.Base(path))
	}
	return toRGBA(img), nil
}

// saveImage encodes JPEG for .jpg/.jpeg paths and falls back to PNG otherwise.
func saveImage(path string, img *image.RGBA) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		return jpeg.Encode(f, flattenAlpha(img), &jpeg.Options{Quality: jpegQuality})
	default:
		return png.Encode(f, img)
	}
}

// flattenAlpha composites onto white because JPEG has no alpha channel.
func flattenAlpha(src *image.RGBA) *image.RGBA {
	needs := false
	for i := 3; i < len(src.Pix); i += 4 {
		if src.Pix[i] != 255 {
			needs = true
			break
		}
	}
	if !needs {
		return src
	}
	dst := cloneImage(src)
	for i := 0; i+3 < len(dst.Pix); i += 4 {
		a := uint16(dst.Pix[i+3])
		dst.Pix[i] = uint8((uint16(dst.Pix[i])*a + 255*(255-a)) / 255)
		dst.Pix[i+1] = uint8((uint16(dst.Pix[i+1])*a + 255*(255-a)) / 255)
		dst.Pix[i+2] = uint8((uint16(dst.Pix[i+2])*a + 255*(255-a)) / 255)
		dst.Pix[i+3] = 255
	}
	return dst
}
