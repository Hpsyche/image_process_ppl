package pplvips

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"testing"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/vips"
)

const testImg = "../testdata/ori.jpg"

func getData() ([]byte, error) {
	return os.ReadFile(testImg)
}

func createJPEGWithOrientation(width, height int, orientation uint16) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(40 * x),
				G: uint8(80 * y),
				B: uint8(255 - 10*x - 20*y),
				A: 255,
			})
		}
	}

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		return nil, err
	}

	exifSegment := []byte{
		0xFF, 0xE1, 0x00, 0x22,
		'E', 'x', 'i', 'f', 0x00, 0x00,
		'I', 'I', 0x2A, 0x00, 0x08, 0x00, 0x00, 0x00,
		0x01, 0x00,
		0x12, 0x01,
		0x03, 0x00,
		0x01, 0x00, 0x00, 0x00,
		byte(orientation), byte(orientation >> 8), 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00,
	}

	data := buf.Bytes()
	res := make([]byte, 0, len(data)+len(exifSegment))
	res = append(res, data[:2]...)
	res = append(res, exifSegment...)
	res = append(res, data[2:]...)
	return res, nil
}

func TestExtractMeta(t *testing.T) {
	t.Log("Starting metadata extraction test...")

	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	// Verify metadata fields
	if meta.Metadata == nil {
		t.Fatal("Metadata is nil")
	}

	t.Logf("Image metadata: Format=%v, Width=%d, Height=%d, Size=%d bytes",
		meta.Metadata.Format,
		meta.Metadata.Width,
		meta.Metadata.Height,
		meta.Metadata.Size)
}

func TestProcess_Resize(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}
	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeResize,
				Resize: &pplModels.Resize{
					Type:   pplModels.ResizeByBigScaleSide,
					Width:  300,
					Height: 300,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
		return
	}
	outputPath := "../testdata/resize_bs_300_300.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_Crop(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeCrop,
				Crop: &pplModels.Crop{
					Width:     300,
					Height:    200,
					SmartCrop: true,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/crop_smart_300_200.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_AspectRatio(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeAspectRatio,
				AspectRatio: &pplModels.AspectRatio{
					Type:            pplModels.AspectRatioGaussianBlurAsBack,
					WidthRatio:      3,
					HeightRatio:     4,
					BlurSigma:       5,
					BlurApproximate: true,
					BlurMarginTop:   10,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/aspect_ratio_blur_3_4.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_Rotate(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeRotate,
				Rotate: &pplModels.Rotate{
					Angle: 90,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/rotate_90.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_Blur(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeBlur,
				Blur: &pplModels.Blur{
					Sigma:       5,
					Approximate: true,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/blur_5_approximate.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_Round(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeRound,
				Round: &pplModels.Round{
					Circle: 100,
					Type:   pplModels.RectRoundType,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/round_rect_100.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_ColorSpace(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeColorSpace,
				ColorSpace: &pplModels.ColorSpace{
					Brightness: 30,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/colorspace_bright_incr_30.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_TextWatermark(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeTextWatermark,
				TextWatermark: &pplModels.TextWatermark{
					Text:      "@hpsyche",
					FontSize:  30,
					Dissolve:  0.15,
					Replicate: true,
					Angle:     45,
					XCount:    3,
					YCount:    4,
					RGB:       []int32{255, 255, 255},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/text_watermark_replicate.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_ImageWatermark(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeImageWatermark,
				ImageWatermark: &pplModels.ImageWatermark{
					WatermarkURL:     "../testdata/github_logo.png",
					HorizontalCenter: true,
					RelativePosition: true,
					PositionY:        -5,
					Dissolve:         1,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/image_watermark.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_HybridWatermark(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeHybridWatermark,
				HybridWatermark: &pplModels.HybridWatermark{
					WatermarkURL:     "../testdata/github_logo.png",
					HorizontalCenter: true,
					RelativePosition: true,
					PositionY:        -5,
					Dissolve:         1,
					Text:             "@hpsyche",
					FontSize:         20,
					RGB:              []int32{255, 255, 255},
					Gap:              10,
					Type:             pplModels.TextBottomImgTop,
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/hybrid_watermark.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_FormatWebp(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		Export: vips.ExportConfig{
			Type:          vips.WEBP,
			Quality:       60,
			StripMetadata: true,
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	outputPath := "../testdata/quality_60.webp"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestMultiProcess(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeResize,
				Resize: &pplModels.Resize{
					Type:  pplModels.ResizeByWidth,
					Width: 400,
				},
			},
			{
				Type: pplModels.ProcessTypeImageWatermark,
				ImageWatermark: &pplModels.ImageWatermark{
					WatermarkURL:     "../testdata/github_logo.png",
					HorizontalCenter: true,
					RelativePosition: true,
					PositionY:        -5,
					Dissolve:         1,
				},
			},
		},
		Export: vips.ExportConfig{
			Type: vips.WEBP,
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}
	outputPath := "../testdata/mutli_process.jpg"
	err = os.WriteFile(outputPath, resMeta.Data, 0644)
	if err != nil {
		t.Fatalf("Failed to save processed image: %v", err)
	}
	t.Logf("Processed image saved to: %s", outputPath)
}

func TestProcess_AutoRotateUpdatesMetadataBeforeSave(t *testing.T) {
	p := NewProcessor()
	data, err := createJPEGWithOrientation(4, 2, 6)
	if err != nil {
		t.Fatalf("Failed to create oriented JPEG: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		Export: vips.ExportConfig{
			AutoRotate: true,
			Type:       vips.JPEG,
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	if resMeta.Metadata.Width != 2 || resMeta.Metadata.Height != 4 {
		t.Fatalf("unexpected metadata size after auto rotate: got=%dx%d want=2x4", resMeta.Metadata.Width, resMeta.Metadata.Height)
	}

	outputMeta, err := p.Metadata(resMeta.Data)
	if err != nil {
		t.Fatalf("Failed to extract metadata from output image: %v", err)
	}
	if outputMeta.Metadata.Width != 2 || outputMeta.Metadata.Height != 4 {
		t.Fatalf("unexpected output size after auto rotate: got=%dx%d want=2x4", outputMeta.Metadata.Width, outputMeta.Metadata.Height)
	}
}

func TestProcess_AutoRotateBeforeResize(t *testing.T) {
	p := NewProcessor()
	data, err := createJPEGWithOrientation(4, 2, 6)
	if err != nil {
		t.Fatalf("Failed to create oriented JPEG: %v", err)
	}

	meta, err := p.Metadata(data)
	if err != nil {
		t.Fatalf("Failed to extract metadata: %v", err)
	}

	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeResize,
				Resize: &pplModels.Resize{
					Type:  pplModels.ResizeByWidth,
					Width: 2,
				},
			},
		},
		Export: vips.ExportConfig{
			AutoRotate: true,
			Type:       vips.JPEG,
		},
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}

	if resMeta.Metadata.Width != 2 || resMeta.Metadata.Height != 4 {
		t.Fatalf("unexpected metadata size after auto rotate + resize: got=%dx%d want=2x4", resMeta.Metadata.Width, resMeta.Metadata.Height)
	}

	outputMeta, err := p.Metadata(resMeta.Data)
	if err != nil {
		t.Fatalf("Failed to extract metadata from output image: %v", err)
	}
	if outputMeta.Metadata.Width != 2 || outputMeta.Metadata.Height != 4 {
		t.Fatalf("unexpected output size after auto rotate + resize: got=%dx%d want=2x4", outputMeta.Metadata.Width, outputMeta.Metadata.Height)
	}
}
