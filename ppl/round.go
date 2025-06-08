package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type Round struct {
}

func (r *Round) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *Round) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.Round == nil {
		return utils.ErrNilProcessJob
	}
	if job.Round.Type == pplModels.InCircleRoundType {
		// Inner circle rounding
		vipsInfo.Round(job.Round.Circle, 0)
	} else {
		// Round corner matrix
		vipsInfo.Round(0, job.Round.Circle)
	}
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
