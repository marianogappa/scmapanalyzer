package scmapanalyzer

import (
	"fmt"
	"image"
	"io/fs"

	"github.com/marianogappa/scmapanalyzer/internal/qoi"
)

// Resource is an icon of the game's top bar. Gas has one per race.
type Resource string

const (
	ResourceMinerals   Resource = "minerals"
	ResourceGasTerran  Resource = "gas_terran"
	ResourceGasProtoss Resource = "gas_protoss"
	ResourceGasZerg    Resource = "gas_zerg"
)

// ResourceImage returns a resource's top bar icon on a transparent background.
func ResourceImage(r Resource) (*image.NRGBA, error) {
	switch r {
	case ResourceMinerals, ResourceGasTerran, ResourceGasProtoss, ResourceGasZerg:
	default:
		return nil, fmt.Errorf("unknown resource %q", r)
	}
	b, err := fs.ReadFile(hdResourceFiles, "hd_resources/"+string(r)+".qoi")
	if err != nil {
		return nil, fmt.Errorf("read resource icon: %w", err)
	}
	return qoi.DecodeToNRGBA(b)
}

// ResourceImagePNG is [ResourceImage] encoded as PNG.
func ResourceImagePNG(r Resource) ([]byte, error) {
	img, err := ResourceImage(r)
	if err != nil {
		return nil, err
	}
	return encodeUnitPNG(img)
}
