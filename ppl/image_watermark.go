package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type ImageWatermark struct {
}

func (r *ImageWatermark) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *ImageWatermark) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.ImageWatermark == nil {
		return utils.ErrNilProcessJob
	}
	cfg := job.ImageWatermark
	watermarkInfo, err := GetWatermarkInfo(cfg.WatermarkURL)
	if err != nil {
		return err
	}
	// Skip processing if the watermark exceeds the original image dimensions
	if watermarkInfo.Width > vipsInfo.Meta.Width || watermarkInfo.Height > vipsInfo.Meta.Height {
		return nil
	}
	if !cfg.RelativePosition {
		if (watermarkInfo.Width+cfg.PositionX) > vipsInfo.Meta.Width ||
			(watermarkInfo.Height+cfg.PositionY > vipsInfo.Meta.Height ||
				(int(cfg.PositionX) < 0 && cfg.PositionX+vipsInfo.Meta.Width < 0) ||
				(int(cfg.PositionY) < 0 && cfg.PositionY+vipsInfo.Meta.Height < 0)) {
			return nil
		}
	}
	vipsInfo.ImageWatermark(vips.WatermarkImageConfig{
		Left:             cfg.PositionX,
		Top:              cfg.PositionY,
		Opacity:          cfg.Dissolve,
		Buf:              watermarkInfo.Data,
		HorizontalCenter: cfg.HorizontalCenter,
		VerticalCenter:   cfg.VerticalCenter,
		XRatio:           cfg.XRatio,
		YRatio:           cfg.YRatio,
		RelativePosition: cfg.RelativePosition,
	})
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
