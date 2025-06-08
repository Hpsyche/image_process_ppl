package pplvips

import (
	"math"

	"github.com/hpsyche/image-process-ppl/utils"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/vips"
)

type TextWatermark struct {
}

func (r *TextWatermark) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *TextWatermark) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.TextWatermark == nil {
		return utils.ErrNilProcessJob
	}
	cfg := job.TextWatermark
	// Skip processing if the watermark exceeds the original image dimensions
	if !cfg.RelativePosition {
		if int32(math.Abs(float64(cfg.PositionX))) >= int32(vipsInfo.Meta.Width) ||
			int32(math.Abs(float64(cfg.PositionY))) >= int32(vipsInfo.Meta.Height) {
			return nil
		}
	}
	vipsInfo.TextWatermark(vips.TextWatermarkConfig{
		Left:             cfg.PositionX,
		Top:              cfg.PositionY,
		Text:             cfg.Text,
		Font:             cfg.Font,
		MarginLeft:       cfg.HorizontalMargin,
		MarginTop:        cfg.VerticalMargin,
		XCount:           cfg.XCount,
		YCount:           cfg.YCount,
		XTextRatio:       cfg.XTextRatio,
		Opacity:          cfg.Dissolve,
		DPI:              utils.GetDPIByFontSize(cfg.FontSize),
		Rotation:         float32(cfg.Angle),
		NoReplicate:      !cfg.Replicate,
		HorizontalCenter: cfg.HorizontalCenter,
		VerticalCenter:   cfg.VerticalCenter,
		RelativePosition: cfg.RelativePosition,
		TextAlign:        vips.Align(cfg.TextAlign),
		Background:       vips.ConvertRGBToColor(cfg.RGB),
	})
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}
