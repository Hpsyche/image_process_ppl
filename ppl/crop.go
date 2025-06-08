package pplvips

import (
	"errors"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

// Crop handles image cropping operations
type Crop struct {
}

// Support checks if the image format is supported for cropping
func (r *Crop) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

// Process executes the cropping operation based on the provided flow information
func (r *Crop) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.Crop == nil {
		return utils.ErrNilProcessJob
	}
	return crop(vipsInfo, job.Crop)
}

// crop performs the actual cropping operation on the image
func crop(vipsInfo *vips.VipsInfo, crop *pplModels.Crop) error {
	width := vipsInfo.Meta.Width
	height := vipsInfo.Meta.Height
	x, y, w, h, err := getCropPosition(crop, width, height)
	// Skip cropping if the crop area exceeds the original image dimensions
	if err == nil && width >= (x+w) && height >= (y+h) {
		vipsInfo.Crop(vips.CropConfig{
			Left:      x,
			Top:       y,
			Width:     w,
			Height:    h,
			SmartCrop: crop.SmartCrop,
		})
		if vipsInfo.Error != nil {
			return vipsInfo.Error
		}
		return nil
	}
	return nil
}

// getCropPosition calculates the crop coordinates and dimensions
func getCropPosition(crop *pplModels.Crop, oriWidth, oriHeight int) (x, y, w, h int, err error) {
	if crop.Center {
		// Center crop: select the middle portion of the image
		x = (oriWidth - crop.Width) / 2
		y = (oriHeight - crop.Height) / 2
		w = crop.Width
		h = crop.Height
		if x < 0 {
			x = 0
			w = oriWidth
		}
		if y < 0 {
			y = 0
			h = oriHeight
		}
		return x, y, w, h, nil
	} else {
		x = crop.PositionX
		y = crop.PositionY
		// Validate position parameters
		if x < 0 || x >= oriWidth || y < 0 || y >= oriHeight {
			return 0, 0, 0, 0, errors.New("invalid crop position")
		}
		w = crop.Width
		h = crop.Height
		// Adjust width and height to fit within original image dimensions
		if oriWidth < x+w {
			w = oriWidth - x
		}
		if oriHeight < y+h {
			h = oriHeight - y
		}
		return x, y, w, h, nil
	}
}
