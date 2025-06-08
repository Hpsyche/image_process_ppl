package vips

/*
#cgo pkg-config: vips
#include "vips/vips.h"
*/
import "C"
import (
	"math"
)

func getAngle(angle Angle) Angle {
	divisor := angle % 90
	if divisor != 0 {
		angle = angle - divisor
	}
	return Angle(math.Min(float64(angle), 270))
}

func applyInCirCle(image *C.VipsImage, inCircleRadius int) (*C.VipsImage, error) {
	var err error
	if inCircleRadius > 0 {
		image, err = vipsCircle(image, inCircleRadius)
		if err != nil {
			return nil, err
		}
	}
	return image, nil
}

func applyRoundedRect(image *C.VipsImage, roundedRectRadius int) (*C.VipsImage, error) {
	var err error
	if roundedRectRadius > 0 {
		image, err = vipsRoundedRect(image, roundedRectRadius)
		if err != nil {
			return nil, err
		}
	}
	return image, nil
}

func watermarkImageWithText(image *C.VipsImage, w TextWatermarkConfig) (*C.VipsImage, error) {
	if w.Text == "" {
		return image, nil
	}

	// Defaults
	if w.Font == "" {
		w.Font = watermarkFont
	}
	if w.Width == 0 {
		w.Width = int(image.Xsize)
	}
	if w.TextAlign < AlignLow || w.TextAlign > AlignHigh {
		w.TextAlign = AlignCenter
	}
	if w.DPI == 0 {
		w.DPI = 150
	}
	if w.Opacity <= 0 || w.Opacity > 1 {
		w.Opacity = 1
	}
	if w.XCount > 0 && w.XTextRatio > 0 {
		// Avoid blur caused by too small text pixels
		w.DPI = 300
	}

	image, err := vipsWatermark(image, w)
	if err != nil {
		return nil, err
	}

	return image, nil
}

func watermarkImageWithAnotherImage(image *C.VipsImage, w WatermarkImageConfig) (*C.VipsImage, error) {
	if len(w.Buf) == 0 {
		return image, nil
	}

	if w.Opacity <= 0 || w.Opacity > 1 {
		w.Opacity = 1
	}

	image, err := vipsDrawWatermark(image, w)
	if err != nil {
		return nil, err
	}

	return image, nil
}

func applyBrightness(image *C.VipsImage, brightness float64) (*C.VipsImage, error) {
	var err error
	if brightness != 0 {
		image, err = vipsBrightness(image, brightness)
		if err != nil {
			return nil, err
		}
	}
	return image, nil
}

func applyContrast(image *C.VipsImage, contrast float64) (*C.VipsImage, error) {
	var err error
	if contrast > 0 {
		image, err = vipsContrast(image, contrast)
		if err != nil {
			return nil, err
		}
	}
	return image, nil
}
