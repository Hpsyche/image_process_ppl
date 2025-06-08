// Package pplvips provides image processing functionality based on libvips
package pplvips

import (
	"fmt"
	"strconv"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

// Resize implements image resizing functionality
type Resize struct {
}

// Support checks if the resize operation is supported for the given image format
func (r *Resize) Support(format vips.ImageType) bool {
	switch format {
	case vips.SVG:
		return false
	default:
		return true
	}
}

// Process performs the image resizing operation based on the provided job configuration
func (r *Resize) Process(vipsInfo *vips.VipsInfo, job *pplModels.FlowInfo) error {
	if job == nil || job.Resize == nil {
		return utils.ErrNilProcessJob
	}
	width := vipsInfo.Meta.Width
	height := vipsInfo.Meta.Height
	targetWidth, targetHeight := getResizeSide(job.Resize, width, height)
	if (width == targetWidth && height == targetHeight) || targetWidth == 0 || targetHeight == 0 {
		return nil
	}
	// Skip stretching if not required
	if (targetWidth > width || targetHeight > height) && !job.Resize.Stretch {
		return nil
	}
	vipsInfo.Resize(targetWidth, targetHeight)
	if vipsInfo.Error != nil {
		return vipsInfo.Error
	}
	return nil
}

// getResizeSide calculates the target dimensions based on the resize type and parameters
func getResizeSide(resize *pplModels.Resize, oriWidth int, oriHeight int) (resWidth, resHeight int) {
	switch resize.Type {
	case pplModels.ResizeByWidth:
		// Resize by width
		resWidth = resize.Width
	case pplModels.ResizeByHeight:
		// Resize by height
		resHeight = resize.Height
	case pplModels.ResizeByLongSide:
		// Resize by the longer side
		if oriWidth > oriHeight {
			resWidth = resize.CompareSize
		} else {
			resHeight = resize.CompareSize
		}
	case pplModels.ResizeByShortSide:
		// Resize by the shorter side
		if oriWidth > oriHeight {
			resHeight = resize.CompareSize
		} else {
			resWidth = resize.CompareSize
		}
	case pplModels.ResizeBySmallScaleSide:
		if resize.Width == 0 || resize.Height == 0 {
			return oriWidth, oriHeight
		}
		// Resize by the smaller scale ratio between width and height
		heightScaleRatio, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", float64(oriHeight)/float64(resize.Height)), 64)
		widthScaleRatio, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", float64(oriWidth)/float64(resize.Width)), 64)
		if heightScaleRatio < widthScaleRatio {
			resHeight = resize.Height
		} else {
			resWidth = resize.Width
		}
	case pplModels.ResizeByBigScaleSide:
		if resize.Width == 0 || resize.Height == 0 {
			return oriWidth, oriHeight
		}
		// Resize by the larger scale ratio between width and height
		heightScaleRatio, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", float64(oriHeight)/float64(resize.Height)), 64)
		widthScaleRatio, _ := strconv.ParseFloat(fmt.Sprintf("%.2f", float64(oriWidth)/float64(resize.Width)), 64)
		if heightScaleRatio > widthScaleRatio {
			resHeight = resize.Height
		} else {
			resWidth = resize.Width
		}
	case pplModels.ResizeForce, pplModels.ResizeFillBackground:
		// Force resize to exact dimensions (may cause distortion)
		return int(resize.Width), int(resize.Height)
	case pplModels.ResizeByScaleRatio:
		// Resize by scale ratio
		return int(float32(oriWidth) * resize.ScaleRatio), int(float32(oriHeight) * resize.ScaleRatio)
	}
	// Calculate the other dimension to maintain aspect ratio
	if resWidth != 0 && oriWidth != 0 {
		resHeight = resWidth * oriHeight / oriWidth
	} else if resHeight != 0 && oriHeight != 0 {
		resWidth = resHeight * oriWidth / oriHeight
	}
	return
}
