package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"github.com/icza/screp/rep/repcmd"
	"github.com/marianogappa/scmapanalyzer/internal/qoi"
	"github.com/marianogappa/scmapanalyzer/tools/hdbake/casc"
)

const (
	upgradeCount = 61
	techCount    = 44
)

// bakeCmdIcons writes the command-card icon of every upgrade and tech screp names to
// <dir>/upgrade<ID>.qoi and <dir>/tech<ID>.qoi, tinted the yellow of an enabled button.
func bakeCmdIcons(st *casc.Storage, dir string) error {
	grp, err := st.ReadFile("HD2/unit/cmdicons/cmdicons.dds.grp")
	if err != nil {
		return err
	}
	frames, err := ddsGrpFrames(grp)
	if err != nil {
		return fmt.Errorf("cmdicons: %w", err)
	}
	upgrades, err := st.ReadFile("arr/upgrades.dat")
	if err != nil {
		return err
	}
	techs, err := st.ReadFile("arr/techdata.dat")
	if err != nil {
		return err
	}
	icons := map[string]int{}
	for _, u := range repcmd.Upgrades {
		icons[fmt.Sprintf("upgrade%d", u.ID)] = int(binary.LittleEndian.Uint16(upgrades[7*upgradeCount*2+int(u.ID)*2:]))
	}
	for _, t := range repcmd.Techs {
		if strings.HasPrefix(t.Name, "Unused") {
			continue
		}
		icons[fmt.Sprintf("tech%d", t.ID)] = int(binary.LittleEndian.Uint16(techs[4*techCount*2+techCount*4+int(t.ID)*2:]))
	}
	ramp, err := yellowIconRamp(st)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for name, icon := range icons {
		if icon >= len(frames) {
			return fmt.Errorf("%s: icon %d out of %d", name, icon, len(frames))
		}
		img, err := decodeDDS(frames[icon])
		if err != nil {
			return fmt.Errorf("%s: icon %d: %w", name, icon, err)
		}
		tint(img, ramp)
		if err := writeQOI(filepath.Join(dir, name+".qoi"), img); err != nil {
			return err
		}
	}
	fmt.Printf("cmd icons: %d\n", len(icons))
	return nil
}

// iconRampLen is the length of each remap in game/ticon.pcx: entry 0 is transparent, 1 the
// brightest shade and 15 the darkest. Its first remap is the yellow of an enabled button.
const iconRampLen = 16

// yellowIconRamp returns the enabled-button colors, brightest first, by resolving ticon.pcx's
// first remap through the game palette.
func yellowIconRamp(st *casc.Storage) ([]color.NRGBA, error) {
	pcx, err := st.ReadFile("game/ticon.pcx")
	if err != nil {
		return nil, err
	}
	wpe, err := st.ReadFile("tileset/badlands.wpe")
	if err != nil {
		return nil, err
	}
	indices, err := decodePCXRow(pcx, iconRampLen)
	if err != nil {
		return nil, fmt.Errorf("ticon.pcx: %w", err)
	}
	ramp := make([]color.NRGBA, 0, iconRampLen-1)
	for _, idx := range indices[1:] {
		ramp = append(ramp, color.NRGBA{wpe[int(idx)*4], wpe[int(idx)*4+1], wpe[int(idx)*4+2], 255})
	}
	return ramp, nil
}

// decodePCXRow returns the first n palette indices of an 8-bit RLE PCX image.
func decodePCXRow(pcx []byte, n int) ([]byte, error) {
	var out []byte
	for i := 128; len(out) < n; {
		if i >= len(pcx) {
			return nil, fmt.Errorf("truncated")
		}
		c := pcx[i]
		i++
		if c < 0xC0 {
			out = append(out, c)
			continue
		}
		if i >= len(pcx) {
			return nil, fmt.Errorf("truncated")
		}
		for range c & 0x3F {
			out = append(out, pcx[i])
		}
		i++
	}
	return out[:n], nil
}

// iconHighlight is the gray HD icons use for their brightest highlights: they stay well below
// white, so mapping 0..255 onto the ramp would leave every icon a dull olive.
const iconHighlight = 160

// tint maps each pixel's gray level onto ramp, the way SD icons are remapped through ticon.pcx:
// iconHighlight and above become the brightest shade and black the darkest.
func tint(img *image.NRGBA, ramp []color.NRGBA) {
	last := float64(len(ramp) - 1)
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] == 0 {
			continue
		}
		gray := (299*float64(img.Pix[i]) + 587*float64(img.Pix[i+1]) + 114*float64(img.Pix[i+2])) / 1000
		pos := max(0, 1-gray/iconHighlight) * last
		lo := int(pos)
		hi := min(lo+1, len(ramp)-1)
		f := pos - float64(lo)
		mix := func(a, b uint8) uint8 { return uint8(float64(a)*(1-f) + float64(b)*f + 0.5) }
		img.Pix[i] = mix(ramp[lo].R, ramp[hi].R)
		img.Pix[i+1] = mix(ramp[lo].G, ramp[hi].G)
		img.Pix[i+2] = mix(ramp[lo].B, ramp[hi].B)
	}
}

// ddsGrpFrames splits a .dds.grp (u32 size, u16 frame count, u16 unknown, then per frame u32
// unknown, u16 width, u16 height, u32 length and a DDS blob) into its DDS blobs.
func ddsGrpFrames(b []byte) ([][]byte, error) {
	if len(b) < 8 {
		return nil, fmt.Errorf("dds.grp: too small")
	}
	n := int(binary.LittleEndian.Uint16(b[4:]))
	frames := make([][]byte, 0, n)
	off := 8
	for i := range n {
		if off+12 > len(b) {
			return nil, fmt.Errorf("dds.grp: frame %d header truncated", i)
		}
		size := int(binary.LittleEndian.Uint32(b[off+8:]))
		off += 12
		if off+size > len(b) {
			return nil, fmt.Errorf("dds.grp: frame %d truncated", i)
		}
		frames = append(frames, b[off:off+size])
		off += size
	}
	return frames, nil
}

func writeQOI(path string, img *image.NRGBA) error {
	b := img.Bounds()
	q, err := qoi.EncodeRGBA(b.Dx(), b.Dy(), img.Pix)
	if err != nil {
		return err
	}
	return os.WriteFile(path, q, 0o644)
}
