package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type Rotate struct {
}

func (r *Rotate) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *Rotate) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.Rotate == nil {
		return utils.ErrNilProcessJob
	}
	vipsInfo.Rotate(vips.Angle(job.Rotate.Angle))
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
