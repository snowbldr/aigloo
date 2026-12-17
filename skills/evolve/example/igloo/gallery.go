package main

// The pictures and numbers for the results page: `go run . gallery`.
// They show the classic igloo beside the best design a one-minute search
// found, and the steps from one to the other, each scored by the same
// model the search used.

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	xdraw "golang.org/x/image/draw"
)

// found is the best design of a one-minute search, `go run . run --minutes 1
// --seed 25`, read from its checkpoint. A timed run makes as many
// generations as the machine allows, so a rerun can land elsewhere.
var found = Genome{
	Domes: []Dome{{X: 1.341, Y: 1.013, A: 1.851, H: 1.553, P: 2.032, M: 1, Bank: 0.153}},
	Angle: 353.04, Sunk: 1.123, Tunnel: []Seg{{Len: 1.994, Turn: 90}}, Seal: true,
}

type step struct {
	name string
	g    Genome
}

// steps goes from the classic igloo to the found design, one change at a
// time.
func steps() []step {
	classic := Dome{A: 1.8, H: 2.1, P: 2, M: 1}
	banked := classic
	banked.Bank = 0.15
	at := []Seg{{Len: 2, Turn: 90}}
	return []step{
		{"classic", Genome{Domes: []Dome{classic}, Sunk: 1.0, Tunnel: []Seg{{Len: 2.5}}}},
		{"+ turn at the wall", Genome{Domes: []Dome{classic}, Sunk: 1.0, Tunnel: at}},
		{"+ step up 0.32 m", Genome{Domes: []Dome{classic}, Sunk: 1.12, Tunnel: at}},
		{"+ chinked", Genome{Domes: []Dome{classic}, Sunk: 1.12, Tunnel: at, Seal: true}},
		{"+ banked", Genome{Domes: []Dome{banked}, Sunk: 1.12, Tunnel: at, Seal: true}},
		{"found", found},
	}
}

func gallery() {
	out := "results"
	must(os.MkdirAll(out, 0o755))
	ss := steps()
	classic, best := ss[0], ss[len(ss)-1]

	// the picture for the page: hand-made designs and the found one
	byName := map[string]Genome{}
	for _, r := range references() {
		byName[r.Name] = r.Genome
	}
	four := []step{
		{"classic igloo", classic.g},
		{"three small domes", byName["three small domes"]},
		{"ring vault", byName["ring vault on a pillar"]},
		{"found by search", best.g},
	}
	hero := image.NewRGBA(image.Rect(0, 0, 2*renderW+8, 2*renderH+8))
	fill(hero, color.RGBA{12, 18, 32, 255})
	for i, s := range four {
		paste(hero, render(legal(s.g), s.name), (i%2)*(renderW+8), (i/2)*(renderH+8), 1)
	}
	save(hero, filepath.Join(out, "igloo.png"))

	// every step, three to a row
	const k, cols = 0.6, 3
	w, h := int(renderW*k), int(renderH*k)
	sheet := image.NewRGBA(image.Rect(0, 0, cols*w+(cols-1)*6, 2*h+6))
	fill(sheet, color.RGBA{12, 18, 32, 255})
	fmt.Println("| Step | Inside, mean | Worst wind | Hours | Score | Checks |")
	fmt.Println("|---|---|---|---|---|---|")
	for i, s := range ss {
		g := legal(s.g)
		paste(sheet, render(g, s.name), (i%cols)*(w+6), (i/cols)*(h+6), k)
		m, r := g.model(), evaluate(g)
		ok := "all pass"
		for name, pass := range r.Checks {
			if !pass {
				ok = "fails " + name
			}
		}
		fmt.Printf("| %s | %.1f C | %.1f C | %.1f | %.1f | %s |\n", s.name, mean(m.Inside), slicesMin(m.Inside), m.Hours, r.Score, ok)
	}
	save(sheet, filepath.Join(out, "steps.png"))

	// the hand-made references, as the search's references sheet shows them
	refs := references()
	rows := (len(refs) + cols - 1) / cols
	rk := 0.5
	rw, rh := int(renderW*rk), int(renderH*rk)
	rs := image.NewRGBA(image.Rect(0, 0, cols*rw+(cols-1)*6, rows*rh+(rows-1)*6))
	fill(rs, color.RGBA{12, 18, 32, 255})
	for i, r := range refs {
		paste(rs, render(legal(r.Genome), r.Name), (i%cols)*(rw+6), (i/cols)*(rh+6), rk)
	}
	save(rs, filepath.Join(out, "references.png"))
	fmt.Println("written:", out)
}

func fill(im *image.RGBA, c color.RGBA) {
	xdraw.Draw(im, im.Bounds(), image.NewUniform(c), image.Point{}, xdraw.Src)
}

func paste(dst *image.RGBA, src image.Image, x, y int, k float64) {
	b := src.Bounds()
	at := image.Rect(x, y, x+int(float64(b.Dx())*k), y+int(float64(b.Dy())*k))
	xdraw.CatmullRom.Scale(dst, at, src, b, xdraw.Src, nil)
}

func save(im image.Image, path string) {
	f, err := os.Create(path)
	must(err)
	must(png.Encode(f, im))
	must(f.Close())
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
