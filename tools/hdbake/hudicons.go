package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"

	"github.com/marianogappa/scmapanalyzer/tools/hdbake/casc"
)

// hudResourceIcons are the resource counters' frames in game/icons.dds.grp.
var hudResourceIcons = []string{"minerals", "gas_zerg", "gas_terran", "gas_protoss"}

// bakeHUDResourceIcons writes the resource icons of the game's top bar to <dir>/<name>.qoi,
// without the blue tile they are drawn on.
func bakeHUDResourceIcons(st *casc.Storage, dir string) error {
	grp, err := st.ReadFile("game/icons.dds.grp")
	if err != nil {
		return err
	}
	frames, err := ddsGrpFrames(grp)
	if err != nil {
		return fmt.Errorf("icons: %w", err)
	}
	if len(frames) < len(hudResourceIcons) {
		return fmt.Errorf("icons: %d frames, want at least %d", len(frames), len(hudResourceIcons))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for i, name := range hudResourceIcons {
		img, err := decodeDDS(frames[i])
		if err != nil {
			return fmt.Errorf("icons: %s: %w", name, err)
		}
		if err := writeQOI(filepath.Join(dir, name+".qoi"), cutOutOfTile(img)); err != nil {
			return err
		}
	}
	fmt.Printf("resource icons: %d\n", len(hudResourceIcons))
	return nil
}

var (
	tileFrame = color.NRGBA{4, 32, 98, 255}
	tileRing  = color.NRGBA{2, 20, 65, 255}
	tilePanel = color.NRGBA{2, 13, 41, 255}
)

// tileColors are the tile's colors at p, whose frame is thicker in the rounded corners. Matching by
// position keeps the dark blue shading at the foot of the minerals, which is close to the frame's.
func tileColors(p image.Point, b image.Rectangle) []color.NRGBA {
	dx, dy := min(p.X, b.Dx()-1-p.X), min(p.Y, b.Dy()-1-p.Y)
	switch {
	case min(dx, dy) < 3, max(dx, dy) < 7:
		return []color.NRGBA{tileFrame, tileRing}
	case min(dx, dy) < 6:
		return []color.NRGBA{tileRing, tilePanel}
	}
	return []color.NRGBA{tilePanel}
}

// tileTolerance is how far DXT compression moves the tile's colors.
const tileTolerance = 18

func isTile(img *image.NRGBA, p image.Point) bool {
	c := img.NRGBAAt(p.X, p.Y)
	if c.A == 0 {
		return true
	}
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= tileTolerance }
	for _, t := range tileColors(p, img.Bounds()) {
		if near(c.R, t.R) && near(c.G, t.G) && near(c.B, t.B) {
			return true
		}
	}
	return false
}

// flood returns the pixels connected to seeds through pixels that belong.
func flood(b image.Rectangle, seeds []image.Point, belongs func(image.Point) bool) map[image.Point]bool {
	region := map[image.Point]bool{}
	var queue []image.Point
	visit := func(p image.Point) {
		if p.In(b) && !region[p] && belongs(p) {
			region[p] = true
			queue = append(queue, p)
		}
	}
	for _, p := range seeds {
		visit(p)
	}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range []image.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			visit(p.Add(d))
		}
	}
	return region
}

// cutOutOfTile returns the drawing without the tile around it, trimmed. The drawing is what is
// connected to the center, which leaves out stray pixels of the tile.
func cutOutOfTile(img *image.NRGBA) *image.NRGBA {
	b := img.Bounds()
	var edge []image.Point
	for y := range b.Dy() {
		for x := range b.Dx() {
			if x == 0 || y == 0 || x == b.Dx()-1 || y == b.Dy()-1 {
				edge = append(edge, image.Pt(x, y))
			}
		}
	}
	tile := flood(b, edge, func(p image.Point) bool { return isTile(img, p) })
	drawing := flood(b, []image.Point{{X: b.Dx() / 2, Y: b.Dy() / 2}}, func(p image.Point) bool { return !tile[p] })
	var trim image.Rectangle
	for p := range drawing {
		trim = trim.Union(image.Rect(p.X, p.Y, p.X+1, p.Y+1))
	}
	out := image.NewNRGBA(image.Rect(0, 0, trim.Dx(), trim.Dy()))
	for p := range drawing {
		out.SetNRGBA(p.X-trim.Min.X, p.Y-trim.Min.Y, img.NRGBAAt(p.X, p.Y))
	}
	return out
}
