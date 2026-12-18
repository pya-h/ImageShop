package main

import (
	"errors"
	"fmt"
	"image"

	"golang.org/x/image/draw"
)

// Rec. 601 luma weights, scaled by lumaScale.
const (
	lumaR     = 299
	lumaG     = 587
	lumaB     = 114
	lumaScale = 1000
)

const (
	// guard against a typo allocating a multi-gigabyte image.
	maxResizePixels = 100_000_000
	// Catmull-Rom only pays off on small outputs.
	fastResizePixels = 4_000_000
)

// toRGBA reuses an existing RGBA image to avoid copying decoded pixels.
func toRGBA(src image.Image) *image.RGBA {
	if ra, ok := src.(*image.RGBA); ok {
		return ra
	}
	b := src.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), src, b.Min, draw.Src)
	return dst
}

func cloneImage(src *image.RGBA) *image.RGBA {
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func mirrorH(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(b)
	for y := 0; y < h; y++ {
		srow := src.Pix[y*src.Stride:]
		drow := dst.Pix[y*dst.Stride:]
		for x := 0; x < w; x++ {
			copy(drow[(w-1-x)*4:], srow[x*4:x*4+4])
		}
	}
	return dst
}

func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}

func toGrayscale(src *image.RGBA) *image.RGBA {
	dst := cloneImage(src)
	for i := 0; i+3 < len(dst.Pix); i += 4 {
		y := (lumaR*int(dst.Pix[i]) + lumaG*int(dst.Pix[i+1]) + lumaB*int(dst.Pix[i+2])) / lumaScale
		dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2] = uint8(y), uint8(y), uint8(y)
	}
	return dst
}

// toSepia applies the classic sepia toning matrix.
func toSepia(src *image.RGBA) *image.RGBA {
	dst := cloneImage(src)
	for i := 0; i+3 < len(dst.Pix); i += 4 {
		r, g, b := int(dst.Pix[i]), int(dst.Pix[i+1]), int(dst.Pix[i+2])
		dst.Pix[i] = clampByte((393*r + 769*g + 189*b) / 1000)
		dst.Pix[i+1] = clampByte((349*r + 686*g + 168*b) / 1000)
		dst.Pix[i+2] = clampByte((272*r + 534*g + 131*b) / 1000)
	}
	return dst
}

func toInverted(src *image.RGBA) *image.RGBA {
	dst := cloneImage(src)
	for i := 0; i+3 < len(dst.Pix); i += 4 {
		dst.Pix[i] = 255 - dst.Pix[i]
		dst.Pix[i+1] = 255 - dst.Pix[i+1]
		dst.Pix[i+2] = 255 - dst.Pix[i+2]
	}
	return dst
}

// rotate turns the image 90°; clockwise selects right.
func rotate(src *image.RGBA, clockwise bool) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		srow := src.Pix[y*src.Stride:]
		for x := 0; x < w; x++ {
			var dx, dy int
			if clockwise {
				dx, dy = h-1-y, x
			} else {
				dx, dy = y, w-1-x
			}
			copy(dst.Pix[dy*dst.Stride+dx*4:], srow[x*4:x*4+4])
		}
	}
	return dst
}

func cropEdges(src *image.RGBA, left, top, right, bottom int) (*image.RGBA, error) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if left < 0 || top < 0 || right < 0 || bottom < 0 {
		return nil, errors.New("cut amounts must be zero or more")
	}
	if left+right >= w || top+bottom >= h {
		return nil, fmt.Errorf("cutting %d left, %d top, %d right, %d bottom would remove the whole %d×%d image",
			left, top, right, bottom, w, h)
	}
	rect := image.Rect(b.Min.X+left, b.Min.Y+top, b.Max.X-right, b.Max.Y-bottom)
	dst := image.NewRGBA(image.Rect(0, 0, rect.Dx(), rect.Dy()))
	draw.Draw(dst, dst.Bounds(), src, rect.Min, draw.Src)
	return dst, nil
}

func resizeImage(src *image.RGBA, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("width and height must be positive numbers")
	}
	if uint64(w)*uint64(h) > maxResizePixels {
		return nil, errors.New("resulting image would be too large (100 megapixel limit)")
	}
	b := src.Bounds()
	if w == b.Dx() && h == b.Dy() {
		return cloneImage(src), nil
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	var scaler draw.Scaler = draw.ApproxBiLinear
	if uint64(w)*uint64(h) <= fastResizePixels {
		scaler = draw.CatmullRom
	}
	scaler.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
	return dst, nil
}
