package evolve

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type caption struct {
	text string
	g    any
}

func savePNG(im image.Image, path string) {
	f, err := os.Create(path)
	must(err)
	defer f.Close()
	must(png.Encode(f, im))
}

// sheet is one picture of several genomes side by side, each with a
// caption. It returns false when the problem has no Draw.
func sheet(sp *space, items []caption, path string) bool {
	if sp.draw == nil || len(items) == 0 {
		return false
	}
	const cell, pad, capH = 260, 8, 30
	cols := min(len(items), 5)
	rows := (len(items) + cols - 1) / cols
	out := image.NewRGBA(image.Rect(0, 0, cols*(cell+pad)+pad, rows*(cell+capH+pad)+pad))
	xdraw.Draw(out, out.Bounds(), image.White, image.Point{}, xdraw.Src)
	face := basicfont.Face7x13
	for i, it := range items {
		x := pad + (i%cols)*(cell+pad)
		y := pad + (i/cols)*(cell+capH+pad)
		im := sp.draw(it.g)
		b := im.Bounds()
		w, h := b.Dx(), b.Dy()
		if w > cell || h > cell { // shrink to fit, never enlarge
			if w >= h {
				w, h = cell, max(1, h*cell/w)
			} else {
				w, h = max(1, w*cell/h), cell
			}
		}
		at := image.Rect(x+(cell-w)/2, y+capH, x+(cell-w)/2+w, y+capH+h)
		xdraw.CatmullRom.Scale(out, at, im, b, xdraw.Src, nil)
		d := font.Drawer{Dst: out, Src: image.NewUniform(color.Black), Face: face}
		for j, line := range strings.Split(it.text, "\n") {
			d.Dot = fixed.P(x, y+11+j*14)
			d.DrawString(line)
		}
	}
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	savePNG(out, path)
	return true
}
