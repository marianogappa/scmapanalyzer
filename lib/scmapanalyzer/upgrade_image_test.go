package scmapanalyzer

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/icza/screp/rep/repcmd"
)

func TestUpgradeImage_everyScrepNameResolves(t *testing.T) {
	for _, u := range repcmd.Upgrades {
		if _, err := UpgradeImage(u.Name); err != nil {
			t.Errorf("upgrade %q: %v", u.Name, err)
		}
	}
	for _, tech := range repcmd.Techs {
		if tech.Name == "Unused 26" || tech.Name == "Unused 33" {
			continue
		}
		if _, err := UpgradeImage(tech.Name); err != nil {
			t.Errorf("tech %q: %v", tech.Name, err)
		}
	}
}

func TestUpgradeImage_nameLookup(t *testing.T) {
	same := [][2]string{
		{"Ion Thrusters (Vulture Speed)", "  ion   THRUSTERS (vulture speed) "},
		{"Ion Thrusters (Vulture Speed)", "Ion Thrusters"},
		{"Spider Mines", "spider mines"},
	}
	for _, p := range same {
		a, err := UpgradeImagePNG(p[0])
		if err != nil {
			t.Fatalf("%q: %v", p[0], err)
		}
		b, err := UpgradeImagePNG(p[1])
		if err != nil {
			t.Fatalf("%q: %v", p[1], err)
		}
		if !bytes.Equal(a, b) {
			t.Errorf("%q and %q resolve to different icons", p[0], p[1])
		}
	}
	for _, name := range []string{"", "Totally Fictional Upgrade", "Unused 26", "Terran Marine"} {
		if _, err := UpgradeImagePNG(name); err == nil {
			t.Errorf("%q: expected error", name)
		}
	}
}

func TestUpgradeImagePNG_oneIconPerRaceIsYellow(t *testing.T) {
	for _, name := range []string{"Terran Infantry Weapons", "Zerg Flyer Attacks", "Protoss Plasma Shields"} {
		b, err := UpgradeImagePNG(name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		bounds := img.Bounds()
		if bounds.Dx() != 64 || bounds.Dy() != 64 {
			t.Errorf("%s: got %v, want 64x64", name, bounds.Size())
		}
		var r, g, bl uint64
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pr, pg, pb, pa := img.At(x, y).RGBA()
				if pa == 0 {
					continue
				}
				r, g, bl = r+uint64(pr), g+uint64(pg), bl+uint64(pb)
			}
		}
		if r < 2*bl || g < 2*bl {
			t.Errorf("%s: average color is not yellow (r=%d g=%d b=%d)", name, r, g, bl)
		}
	}
}
