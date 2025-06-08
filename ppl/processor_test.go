package pplvips

import (
	"os"
	"testing"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/vips"
)

const testImg = "../testdata/ori.jpg"

func getData() ([]byte, error) {
	return os.ReadFile(testImg)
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
