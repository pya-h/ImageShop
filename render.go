package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strings"

	"github.com/muesli/termenv"
)

const (
	// upper half block draws foreground on top and background below.
	halfBlock = "▀"
	// ordered dark-to-light ramp for monochrome terminals.
	asciiRamp = " .:-=+*#%@"
)

type preview struct {
	profile termenv.Profile
	palette [256][3]uint16
	near256 map[uint32]int

	cachedImg              *image.RGBA
	cachedW, cachedH       int
	cachedOut              string
	cachedCols, cachedRows int
}

func newPreview() *preview {
	return &preview{
		profile: detectProfile(),
		palette: buildXtermPalette(),
		near256: map[uint32]int{},
	}
}

func detectProfile() termenv.Profile {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return termenv.Ascii
	}
	return termenv.NewOutput(os.Stdout).ColorProfile()
}

func buildXtermPalette() [256][3]uint16 {
	var pal [256][3]uint16
	base := [16][3]uint16{
		{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0},
		{0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
		{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
		{0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
	}
	copy(pal[:], base[:])

	levels := [6]uint16{0, 95, 135, 175, 215, 255}
	i := 16
	for r := range levels {
		for g := range levels {
			for b := range levels {
				pal[i] = [3]uint16{levels[r], levels[g], levels[b]}
				i++
			}
		}
	}
	for j := 0; j < 24; j++ {
		v := uint16(8 + 10*j)
		pal[232+j] = [3]uint16{v, v, v}
	}
	return pal
}

func (p *preview) render(img *image.RGBA, maxW, maxH int) (string, int, int) {
	if img == nil || maxW < 1 || maxH < 1 {
		return "", 0, 0
	}
	if img == p.cachedImg && maxW == p.cachedW && maxH == p.cachedH {
		return p.cachedOut, p.cachedCols, p.cachedRows
	}

	// half-block cells pack two pixel rows into one terminal row.
	fitH := maxH
	if p.profile != termenv.Ascii {
		fitH = maxH * 2
	}
	ow, oh := fitSize(img.Bounds(), maxW, fitH)

	var out string
	if p.profile == termenv.Ascii {
		out = p.renderASCII(img, ow, oh)
	} else {
		out = p.renderBlocks(img, ow, oh)
	}
	rows := (oh + 1) / 2
	if p.profile == termenv.Ascii {
		rows = oh
	}

	p.cachedImg, p.cachedW, p.cachedH = img, maxW, maxH
	p.cachedOut, p.cachedCols, p.cachedRows = out, ow, rows
	return out, ow, rows
}

func fitSize(b image.Rectangle, maxW, maxH int) (int, int) {
	bw, bh := b.Dx(), b.Dy()
	s := math.Min(float64(maxW)/float64(bw), float64(maxH)/float64(bh))
	if s > 1 {
		s = 1
	}
	ow := max(1, int(float64(bw)*s))
	oh := max(1, int(float64(bh)*s))
	return ow, oh
}

func grid(img *image.RGBA, ow, oh int) []color.RGBA {
	b := img.Bounds()
	bw, bh := b.Dx(), b.Dy()
	out := make([]color.RGBA, ow*oh)
	for oy := 0; oy < oh; oy++ {
		y0 := oy * bh / oh
		y1 := (oy + 1) * bh / oh
		if y1 <= y0 {
			y1 = y0 + 1
		}
		if y1 > bh {
			y1 = bh
		}
		for ox := 0; ox < ow; ox++ {
			x0 := ox * bw / ow
			x1 := (ox + 1) * bw / ow
			if x1 <= x0 {
				x1 = x0 + 1
			}
			if x1 > bw {
				x1 = bw
			}
			out[oy*ow+ox] = boxAvg(img, x0, y0, x1, y1)
		}
	}
	return out
}

func boxAvg(img *image.RGBA, x0, y0, x1, y1 int) color.RGBA {
	var r, g, bl uint64
	n := uint64((x1 - x0) * (y1 - y0))
	stride := img.Stride
	for y := y0; y < y1; y++ {
		off := y * stride
		row := img.Pix[off : off+x1*4]
		for x := x0; x < x1; x++ {
			i := x * 4
			r += uint64(row[i])
			g += uint64(row[i+1])
			bl += uint64(row[i+2])
		}
	}
	return color.RGBA{uint8(r / n), uint8(g / n), uint8(bl / n), 255}
}

func (p *preview) nearest256(c color.RGBA) int {
	key := uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
	if idx, ok := p.near256[key]; ok {
		return idx
	}
	best, bestD := 0, 1<<24
	for i := range p.palette {
		pc := &p.palette[i]
		dr, dg, db := int(pc[0])-int(c.R), int(pc[1])-int(c.G), int(pc[2])-int(c.B)
		d := dr*dr + dg*dg + db*db
		if d < bestD {
			bestD, best = d, i
		}
	}
	p.near256[key] = best
	return best
}

func (p *preview) renderBlocks(img *image.RGBA, ow, oh int) string {
	g := grid(img, ow, oh)
	trueColor := p.profile == termenv.TrueColor

	keys := make([]uint32, len(g))
	for i, c := range g {
		if trueColor {
			keys[i] = uint32(c.R)<<16 | uint32(c.G)<<8 | uint32(c.B)
		} else {
			keys[i] = uint32(p.nearest256(c))
		}
	}

	var sb strings.Builder
	for oy := 0; oy+1 < oh; oy += 2 {
		writeBlockRow(&sb, keys[oy*ow:(oy+1)*ow], keys[(oy+1)*ow:(oy+2)*ow], trueColor)
	}
	if oh%2 == 1 {
		// duplicate the last row so an odd height keeps the image's shape.
		last := keys[(oh-1)*ow : oh*ow]
		writeBlockRow(&sb, last, last, trueColor)
	}
	return sb.String()
}

// writeBlockRow batches runs of identical cells into one escape pair.
func writeBlockRow(sb *strings.Builder, top, bot []uint32, trueColor bool) {
	const noKey = uint32(0xFFFFFFFF)
	lastFG, lastBG := noKey, noKey
	x := 0
	for x < len(top) {
		fg, bg := top[x], bot[x]
		run := 1
		for x+run < len(top) && top[x+run] == fg && bot[x+run] == bg {
			run++
		}
		if fg != lastFG || bg != lastBG {
			if trueColor {
				fmt.Fprintf(sb, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm",
					fg>>16&0xFF, fg>>8&0xFF, fg&0xFF,
					bg>>16&0xFF, bg>>8&0xFF, bg&0xFF)
			} else {
				fmt.Fprintf(sb, "\x1b[38;5;%dm\x1b[48;5;%dm", fg, bg)
			}
			lastFG, lastBG = fg, bg
		}
		sb.WriteString(strings.Repeat(halfBlock, run))
		x += run
	}
	sb.WriteString("\x1b[0m\n")
}

func (p *preview) renderASCII(img *image.RGBA, ow, oh int) string {
	g := grid(img, ow, oh)
	var sb strings.Builder
	for oy := 0; oy < oh; oy++ {
		for ox := 0; ox < ow; ox++ {
			c := g[oy*ow+ox]
			lum := (lumaR*int(c.R) + lumaG*int(c.G) + lumaB*int(c.B)) / lumaScale
			idx := lum * (len(asciiRamp) - 1) / 255
			sb.WriteByte(asciiRamp[idx])
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
