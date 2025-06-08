package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type Blur struct {
}

func (r *Blur) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *Blur) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.Blur == nil {
		return utils.ErrNilProcessJob
	}
	vipsInfo.Blur(job.Blur.Sigma, job.Blur.Approximate)
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
