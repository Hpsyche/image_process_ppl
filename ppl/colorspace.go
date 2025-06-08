package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type ColorSpace struct {
}

func (r *ColorSpace) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *ColorSpace) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.ColorSpace == nil {
		return utils.ErrNilProcessJob
	}
	cfg := job.ColorSpace
	vipsInfo.ColorSpace(cfg.Brightness, cfg.Contrast)
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
