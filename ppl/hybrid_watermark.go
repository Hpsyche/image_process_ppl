package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type HybridWatermark struct {
}

func (r *HybridWatermark) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *HybridWatermark) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.HybridWatermark == nil {
		return utils.ErrNilProcessJob
	}
	cfg := job.HybridWatermark
	watermarkInfo, err := GetWatermarkInfo(cfg.WatermarkURL)
	if err != nil {
		return err
	}
	vipsInfo.HybridWatermark(vips.HybridWatermarkConfig{
		Text:             cfg.Text,
		TextColor:        vips.ConvertRGBToColor(cfg.RGB),
		Font:             cfg.Font,
		TextAlign:        vips.Align(cfg.TextAlign),
		DPI:              utils.GetDPIByFontSize(cfg.FontSize),
		Opacity:          cfg.Dissolve,
		Buf:              watermarkInfo.Data,
		Left:             cfg.PositionX,
		Top:              cfg.PositionY,
		HorizontalCenter: cfg.HorizontalCenter,
		VerticalCenter:   cfg.VerticalCenter,
		PositionType:     vips.HybridWatermarkType(cfg.Type),
		Gap:              cfg.Gap,
		XRatio:           cfg.XRatio,
		HybridAlign:      vips.Align(cfg.HybridAlign),
		RelativePosition: cfg.RelativePosition,
	})
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
