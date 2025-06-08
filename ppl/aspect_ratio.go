package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

type AspectRatio struct {
}

func (r *AspectRatio) Support(format vips.ImageType) bool {
	switch format {
	case vips.GIF, vips.SVG:
		return false
	default:
		return true
	}
}

func (r *AspectRatio) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.AspectRatio == nil {
		return utils.ErrNilProcessJob
	}
	cfg := job.AspectRatio
	var err error
	var destWidth, destHeight int
	switch cfg.Type {
	case pplModels.AspectRatioCenterCrop, pplModels.AspectRatioSmartCrop:
		var smartCrop bool
		if cfg.Type == pplModels.AspectRatioSmartCrop {
			smartCrop = true
		}
		// Crop from center according to ratio
		destWidth, destHeight = r.getCropSize(vipsInfo, cfg)
		err = crop(vipsInfo, &pplModels.Crop{
			Width:     destWidth,
			Height:    destHeight,
			Center:    true,
			SmartCrop: smartCrop,
		})
	case pplModels.AspectRatioAddBackGround:
		// Add background to achieve width-height ratio
		destWidth, destHeight = r.getAddBGSize(vipsInfo, cfg)
		vipsInfo.ResizeWithFill(destWidth, destHeight, vips.ConvertRGBToColor(cfg.RGB))
		err = vipsInfo.Error
	case pplModels.AspectRatioGaussianBlurAsBack:
		// Apply Gaussian blur to original image and embed new image
		var top, left int
		destWidth, destHeight, top, left = r.getBlurPosition(vipsInfo, cfg)
		vipsInfo.AddBlurBackGround(vips.AddBlurBGConfig{
			Width:           destWidth,
			Height:          destHeight,
			MarginLeft:      left,
			MarginTop:       top,
			BlurSigma:       cfg.BlurSigma,
			BlurApproximate: cfg.BlurApproximate,
		})
		err = vipsInfo.Error
	}
	if err != nil {
		return err
	}
	return nil
}

// getCropSize calculates the crop size based on aspect ratio
func (r *AspectRatio) getCropSize(vipsInfo *vips.VipsInfo, cfg *pplModels.AspectRatio) (resWidth, resHeight int) {
	if cfg.WidthRatio == 0 || cfg.HeightRatio == 0 {
		return vipsInfo.Meta.Width, vipsInfo.Meta.Height
	}
	wRatio := float64(vipsInfo.Meta.Width) / float64(cfg.WidthRatio)
	hRatio := float64(vipsInfo.Meta.Height) / float64(cfg.HeightRatio)
	if wRatio < hRatio {
		resWidth, resHeight = vipsInfo.Meta.Width, int(wRatio*float64(cfg.HeightRatio))
		return
	}
	resWidth, resHeight = int(hRatio*float64(cfg.WidthRatio)), vipsInfo.Meta.Height
	return
}

// getAddBGSize calculates the total size after adding background
func (r *AspectRatio) getAddBGSize(vipsInfo *vips.VipsInfo, cfg *pplModels.AspectRatio) (resWidth, resHeight int) {
	if cfg.WidthRatio == 0 || cfg.HeightRatio == 0 {
		return vipsInfo.Meta.Width, vipsInfo.Meta.Height
	}
	wRatio := float64(vipsInfo.Meta.Width) / float64(cfg.WidthRatio)
	hRatio := float64(vipsInfo.Meta.Height) / float64(cfg.HeightRatio)
	if wRatio < hRatio {
		resWidth, resHeight = int(hRatio*float64(cfg.WidthRatio)), vipsInfo.Meta.Height
		return
	}
	resWidth, resHeight = vipsInfo.Meta.Width, int(wRatio*float64(cfg.HeightRatio))
	return
}

// getBlurPosition calculates the position for blur effect
func (r *AspectRatio) getBlurPosition(vipsInfo *vips.VipsInfo, cfg *pplModels.AspectRatio) (destWidth, destHeight, top, left int) {
	destWidth, destHeight = r.getAddBGSize(vipsInfo, cfg)
	if cfg.BlurHorizontalCenter {
		// Center horizontally
		left = (destWidth - vipsInfo.Meta.Width) / 2
	}
	if cfg.BlurVerticalCenter {
		// Center vertically
		top = (destHeight - vipsInfo.Meta.Height) / 2
	}
	if val := cfg.BlurMarginLeft; val != 0 {
		// Relative distance from left edge, negative value means from right
		if val > 0 {
			left = val * destWidth / 100
		} else {
			left = destWidth + val*destWidth/100 - vipsInfo.Meta.Width
		}
	}
	if val := cfg.BlurMarginTop; val != 0 {
		// Relative distance from top edge, negative value means from bottom
		if val > 0 {
			top = val * destHeight / 100
		} else {
			top = destHeight + val*destHeight/100 - vipsInfo.Meta.Height
		}
	}
	if left+vipsInfo.Meta.Width > destWidth {
		left = destWidth - vipsInfo.Meta.Width
	}
	if top+vipsInfo.Meta.Height > destHeight {
		top = destHeight - vipsInfo.Meta.Height
	}
	return
}
