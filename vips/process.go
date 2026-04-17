package vips

import "C"
import "github.com/hpsyche/image-process-ppl/utils"

func Decode(data []byte) (*VipsInfo, error) {
	return DecodeWithKnownTargetType(data, UNKNOWN)
}

func DecodeWithKnownTargetType(data []byte, targetType ImageType) (*VipsInfo, error) {
	image, imageType, err := vipsReadInternal(data, targetType)
	if err != nil {
		return nil, err
	}
	return &VipsInfo{
		Data:  data,
		Image: image,
		Meta: ImageMeta{
			Type:   imageType,
			Width:  int(image.Xsize),
			Height: int(image.Ysize),
		},
	}, nil
}

func (i *VipsInfo) Rotate(angle Angle) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsRotate(i.Image, getAngle(angle))
	return i
}

func (i *VipsInfo) FlipHorizontal() *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsFlipHorizontal(i.Image)
	return i
}

func (i *VipsInfo) AutoRotate() *VipsInfo {
	if i.Error != nil {
		return i
	}
	// Decode-from-buffer does not reliably expose EXIF orientation to libvips on every build,
	// so prefer parsing the original JPEG bytes ourselves and only fall back to vips_autorot.
	if angle, flipHorizontal, ok := autoRotateTransform(i.Data); ok {
		if angle != D0 {
			i.Rotate(angle)
		}
		if i.Error != nil {
			return i
		}
		if flipHorizontal {
			i.FlipHorizontal()
		}
		return i
	}
	i.Image, i.Error = vipsAutoRotate(i.Image)
	return i
}

func (i *VipsInfo) Round(inCircleRadius, roundedRectRadius int) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = applyInCirCle(i.Image, inCircleRadius)
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = applyRoundedRect(i.Image, roundedRectRadius)
	if i.Error != nil {
		return i
	}
	return i
}

func (i *VipsInfo) Resize(width, height int) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsResizeForce(i.Image, width, height)
	return i
}

func (i *VipsInfo) ResizeWithFill(width, height int, background Color) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsResize(i.Image, width, height)
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsGravity(i.Image, width, height, background)
	return i
}

func (i *VipsInfo) ImageWatermark(cfg WatermarkImageConfig) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = watermarkImageWithAnotherImage(i.Image, cfg)
	return i
}

func (i *VipsInfo) HybridWatermark(cfg HybridWatermarkConfig) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsHybridWatermark(i.Image, cfg)
	return i
}

func (i *VipsInfo) ColorSpace(brightness, contrast float64) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = applyBrightness(i.Image, brightness)
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = applyContrast(i.Image, contrast)
	if i.Error != nil {
		return i
	}
	return i
}

func (i *VipsInfo) AddBlurBackGround(bg AddBlurBGConfig) *VipsInfo {
	if i.Error != nil {
		return i
	}
	// 1. Resize to specified size
	i.Image, i.Error = vipsResizeForce(i.Image, bg.Width, bg.Height)
	if i.Error != nil {
		return i
	}
	// 2. Gaussian blur processing
	i.Image, i.Error = vipsBlur(i.Image, bg.BlurSigma, bg.BlurApproximate)
	if i.Error != nil {
		return i
	}
	// 3. Paste original image
	i.Image, i.Error = watermarkImageWithAnotherImage(i.Image, WatermarkImageConfig{
		Left: bg.MarginLeft,
		Top:  bg.MarginTop,
		Buf:  i.Data,
	})
	return i
}

func (i *VipsInfo) Crop(crop CropConfig) *VipsInfo {
	if i.Error != nil {
		return i
	}
	if crop.SmartCrop {
		i.Image, i.Error = vipsSmartCrop(i.Image, crop.Width, crop.Height)
		return i
	}
	// If the crop area exceeds the size, crop with the maximum boundary
	if crop.Width > int(i.Image.Xsize)-crop.Left {
		crop.Width = int(i.Image.Xsize) - crop.Left
	}
	if crop.Height > int(i.Image.Ysize)-crop.Top {
		crop.Height = int(i.Image.Ysize) - crop.Top
	}
	i.Image, i.Error = vipsCrop(i.Image, crop.Left, crop.Top, crop.Width, crop.Height)
	return i
}

func (i *VipsInfo) Blur(sigma int, approximate bool) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = vipsBlur(i.Image, sigma, approximate)
	return i
}

func (i *VipsInfo) TextWatermark(cfg TextWatermarkConfig) *VipsInfo {
	if i.Error != nil {
		return i
	}
	i.Image, i.Error = watermarkImageWithText(i.Image, cfg)
	return i
}

func (i *VipsInfo) Clear() {
	if i.Error != nil || i.HasCleaned {
		return
	}
	if i.Image != nil {
		clearImage(i.Image)
	}
	i.HasCleaned = true
}

// Save processes and exports the image according to the provided configuration
// It handles image format conversion, compression, and optimization based on ExportConfig settings
// Returns the processed image data as bytes and any error that occurred during processing
func (i *VipsInfo) Save(cfg ExportConfig) ([]byte, error) {
	// Check for any existing errors before proceeding
	if i.Error != nil {
		return nil, i.Error
	}

	// Initialize save options with default values and apply configuration
	saveOpt := getDefaultOption(cfg)
	saveOpt.OriType = i.Meta.Type
	saveOpt.Interlace = cfg.Interlace
	saveOpt.Background = cfg.Background
	saveOpt.fix(i.Meta.Type)

	// Validate if the target format is supported
	if !isTypeSupportedSave(saveOpt.Type) {
		defer clearImage(i.Image)
		i.Error = utils.ErrUnsupportedImageType
		return nil, i.Error
	}

	// Pre-process the image according to save options
	// This may include format-specific optimizations and transformations
	i.Image, i.Error = preSave(i.Image, saveOpt)
	if i.Error != nil {
		return nil, i.Error
	}

	// Save the processed image to bytes with the specified options
	data, err := saveImage(i.Image, saveOpt)

	// Mark the image as cleaned to prevent memory leaks
	i.HasCleaned = true
	return data, err
}
