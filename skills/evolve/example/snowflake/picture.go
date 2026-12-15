package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// px is the size of one cell in a picture: the distance between the centres
// of two neighbouring cells.
const px = 4.0

var (
	night   = color.RGBA{18, 28, 52, 255}    // the sky
	ice     = color.RGBA{240, 248, 255, 255} // grown and in the target
	extra   = color.RGBA{90, 200, 255, 255}  // grown, not in the target
	missing = color.RGBA{230, 90, 120, 255}  // in the target, not grown
)

// paint draws one mask (or two, compared) on the hex grid. Every pixel finds
// the cell it falls in, so cells come out as hexagons.
func paint(colour func(i int) color.RGBA) *image.RGBA {
	side := int(math.Ceil(2 * float64(R) * px))
	im := image.NewRGBA(image.Rect(0, 0, side, side))
	half := float64(side) / 2
	for y := range side {
		for x := range side {
			cx, cy := (float64(x)+0.5-half)/px, (float64(y)+0.5-half)/px
			// the inverse of cellXY, then cube rounding
			r := cy * 2 / math.Sqrt(3)
			q := cx - r/2
			h := roundHex(q, r)
			col := night
			if dist(h) < R {
				col = colour(index(h))
			}
			im.SetRGBA(x, y, col)
		}
	}
	return im
}

func roundHex(q, r float64) hex {
	s := -q - r
	rq, rr, rs := math.Round(q), math.Round(r), math.Round(s)
	dq, dr, ds := math.Abs(rq-q), math.Abs(rr-r), math.Abs(rs-s)
	switch {
	case dq > dr && dq > ds:
		rq = -rr - rs
	case dr > ds:
		rr = -rq - rs
	}
	return hex{int(rq), int(rr)}
}

// drawMask is a mask alone, in ice on the night sky.
func drawMask(m []bool) *image.RGBA {
	return paint(func(i int) color.RGBA {
		if m[i] {
			return ice
		}
		return night
	})
}

// drawAgainst is a grown flake laid over its target, turned the way that
// matches best: white where both agree, blue where ice grew that the target
// lacks, pink where the target has ice that did not grow.
func drawAgainst(grown, target []bool) *image.RGBA {
	return paint(func(i int) color.RGBA {
		switch {
		case grown[i] && target[i]:
			return ice
		case grown[i]:
			return extra
		case target[i]:
			return missing
		}
		return night
	})
}

// contactSheet lays pictures in a grid with captions above each.
func contactSheet(ims []image.Image, captions []string, cols int, path string) {
	const pad, capH = 10, 46
	cell := ims[0].Bounds().Dx()
	rows := (len(ims) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cols*(cell+pad)+pad, rows*(cell+capH+pad)+pad))
	for i := range out.Pix {
		out.Pix[i] = 255
	}
	face := basicfont.Face7x13
	for i, im := range ims {
		x := pad + (i%cols)*(cell+pad)
		y := pad + (i/cols)*(cell+capH+pad)
		b := im.Bounds()
		for yy := range b.Dy() {
			for xx := range b.Dx() {
				out.Set(x+xx, y+capH+yy, im.At(b.Min.X+xx, b.Min.Y+yy))
			}
		}
		d := font.Drawer{Dst: out, Src: image.NewUniform(color.Black), Face: face}
		for j, line := range strings.Split(captions[i], "\n") {
			d.Dot = fixed.P(x, y+11+j*14)
			d.DrawString(line)
		}
	}
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(png.Encode(f, out))
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
