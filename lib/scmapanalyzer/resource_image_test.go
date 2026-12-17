package scmapanalyzer

import (
	"bytes"
	"image/png"
	"testing"
)

func TestResourceImagePNG_iconsAreCutOutAndColored(t *testing.T) {
	for _, r := range []Resource{ResourceMinerals, ResourceGasTerran, ResourceGasProtoss, ResourceGasZerg} {
		b, err := ResourceImagePNG(r)
		if err != nil {
			t.Fatalf("%s: %v", r, err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", r, err)
		}
		bounds := img.Bounds()
		if bounds.Dx() < 40 || bounds.Dy() < 40 {
			t.Errorf("%s: got %v, want at least 40x40", r, bounds.Size())
		}
		for _, x := range []int{bounds.Min.X, bounds.Max.X - 1} {
			for _, y := range []int{bounds.Min.Y, bounds.Max.Y - 1} {
				if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
					t.Errorf("%s: corner %d,%d is not transparent", r, x, y)
				}
			}
		}
		var green, blue, opaque int
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				_, pg, pb, pa := img.At(x, y).RGBA()
				if pa == 0 {
					continue
				}
				opaque++
				green += int(pg)
				blue += int(pb)
			}
		}
		if opaque*2 < bounds.Dx()*bounds.Dy() {
			t.Errorf("%s: only %d opaque pixels of %v", r, opaque, bounds.Size())
		}
		if wantBlue := r == ResourceMinerals; (blue > green) != wantBlue {
			t.Errorf("%s: green=%d blue=%d", r, green, blue)
		}
	}
}

func TestResourceImage_unknown(t *testing.T) {
	for _, r := range []Resource{"", "gas", "../hd_units/u0"} {
		if _, err := ResourceImagePNG(r); err == nil {
			t.Errorf("%q: expected error", r)
		}
	}
}
