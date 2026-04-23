package main

import (
	"encoding/json"
	"fmt"
	"strings"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/vips"
)

type assetResolver func(fieldName, urlValue string) (string, error)

type processRequest struct {
	Export exportRequest     `json:"export"`
	Steps  []flowStepRequest `json:"steps,omitempty"`
}

type flowStepRequest struct {
	ID         string          `json:"id,omitempty"`
	Type       string          `json:"type"`
	Label      string          `json:"label,omitempty"`
	Params     json.RawMessage `json:"params,omitempty"`
	AssetField string          `json:"assetField,omitempty"`
	AssetURL   string          `json:"assetUrl,omitempty"`
}

type exportRequest struct {
	Format          string `json:"format"`
	Quality         int    `json:"quality"`
	Lossless        bool   `json:"lossless"`
	Palette         bool   `json:"palette"`
	SmartSubSample  bool   `json:"smartSubSample"`
	StripMetadata   bool   `json:"stripMetadata"`
	AutoRotate      bool   `json:"autoRotate"`
	Interlace       bool   `json:"interlace"`
	Speed           int    `json:"speed"`
	MaxSizeLimit    int    `json:"maxSizeLimit"`
	BackgroundColor string `json:"backgroundColor"`
}

type resizeRequest struct {
	Mode        string  `json:"mode"`
	Width       int     `json:"width"`
	Height      int     `json:"height"`
	CompareSize int     `json:"compareSize"`
	Stretch     bool    `json:"stretch"`
	ScaleRatio  float32 `json:"scaleRatio"`
}

type cropRequest struct {
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	PositionX int  `json:"positionX"`
	PositionY int  `json:"positionY"`
	Center    bool `json:"center"`
	SmartCrop bool `json:"smartCrop"`
}

type aspectRatioRequest struct {
	Mode                 string `json:"mode"`
	WidthRatio           int    `json:"widthRatio"`
	HeightRatio          int    `json:"heightRatio"`
	BackgroundColor      string `json:"backgroundColor"`
	BlurSigma            int    `json:"blurSigma"`
	BlurMarginLeft       int    `json:"blurMarginLeft"`
	BlurMarginTop        int    `json:"blurMarginTop"`
	BlurHorizontalCenter bool   `json:"blurHorizontalCenter"`
	BlurVerticalCenter   bool   `json:"blurVerticalCenter"`
	BlurApproximate      bool   `json:"blurApproximate"`
}

type rotateRequest struct {
	Angle int `json:"angle"`
}

type blurRequest struct {
	Sigma       int  `json:"sigma"`
	Approximate bool `json:"approximate"`
}

type roundRequest struct {
	Mode   string `json:"mode"`
	Circle int    `json:"circle"`
}

type colorSpaceRequest struct {
	Brightness float64 `json:"brightness"`
	Contrast   float64 `json:"contrast"`
}

type textWatermarkRequest struct {
	Text             string  `json:"text"`
	Color            string  `json:"color"`
	FontSize         int     `json:"fontSize"`
	Font             string  `json:"font"`
	Dissolve         float32 `json:"dissolve"`
	Angle            int     `json:"angle"`
	TextAlign        string  `json:"textAlign"`
	PositionX        int     `json:"positionX"`
	PositionY        int     `json:"positionY"`
	HorizontalCenter bool    `json:"horizontalCenter"`
	VerticalCenter   bool    `json:"verticalCenter"`
	RelativePosition bool    `json:"relativePosition"`
	Replicate        bool    `json:"replicate"`
	HorizontalMargin int     `json:"horizontalMargin"`
	VerticalMargin   int     `json:"verticalMargin"`
	XCount           int     `json:"xCount"`
	YCount           int     `json:"yCount"`
	XTextRatio       int     `json:"xTextRatio"`
}

type imageWatermarkRequest struct {
	PositionX        int     `json:"positionX"`
	PositionY        int     `json:"positionY"`
	Dissolve         float32 `json:"dissolve"`
	HorizontalCenter bool    `json:"horizontalCenter"`
	VerticalCenter   bool    `json:"verticalCenter"`
	RelativePosition bool    `json:"relativePosition"`
	XRatio           int     `json:"xRatio"`
	YRatio           int     `json:"yRatio"`
}

type hybridWatermarkRequest struct {
	Text             string  `json:"text"`
	Color            string  `json:"color"`
	FontSize         int     `json:"fontSize"`
	Font             string  `json:"font"`
	Dissolve         float32 `json:"dissolve"`
	PositionX        int     `json:"positionX"`
	PositionY        int     `json:"positionY"`
	HorizontalCenter bool    `json:"horizontalCenter"`
	VerticalCenter   bool    `json:"verticalCenter"`
	RelativePosition bool    `json:"relativePosition"`
	Gap              int     `json:"gap"`
	XRatio           int     `json:"xRatio"`
	TextAlign        string  `json:"textAlign"`
	HybridAlign      string  `json:"hybridAlign"`
	Mode             string  `json:"mode"`
}

func (r *processRequest) toProcessInfo(resolveAsset assetResolver) (*pplModels.ImageProcessInfo, error) {
	flows := make([]*pplModels.FlowInfo, 0, len(r.Steps))
	for idx, step := range r.Steps {
		flow, err := step.toFlowInfo(resolveAsset)
		if err != nil {
			return nil, fmt.Errorf("step %d (%s): %w", idx+1, step.Type, err)
		}
		if flow != nil {
			flows = append(flows, flow)
		}
	}

	exportCfg, err := r.Export.toExportConfig()
	if err != nil {
		return nil, err
	}

	return &pplModels.ImageProcessInfo{
		FlowInfos: flows,
		Export:    exportCfg,
	}, nil
}

func (s flowStepRequest) toFlowInfo(resolveAsset assetResolver) (*pplModels.FlowInfo, error) {
	switch s.Type {
	case string(pplModels.ProcessTypeResize):
		var params resizeRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeResize,
			Resize: &pplModels.Resize{
				Type:        mapResizeType(params.Mode),
				Width:       params.Width,
				Height:      params.Height,
				CompareSize: params.CompareSize,
				Stretch:     params.Stretch,
				ScaleRatio:  params.ScaleRatio,
			},
		}, nil
	case string(pplModels.ProcessTypeCrop):
		var params cropRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeCrop,
			Crop: &pplModels.Crop{
				Width:     params.Width,
				Height:    params.Height,
				PositionX: params.PositionX,
				PositionY: params.PositionY,
				Center:    params.Center,
				SmartCrop: params.SmartCrop,
			},
		}, nil
	case string(pplModels.ProcessTypeAspectRatio):
		var params aspectRatioRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		rgb, err := parseHexColor(params.BackgroundColor, false)
		if err != nil {
			return nil, fmt.Errorf("invalid aspect ratio background color: %w", err)
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeAspectRatio,
			AspectRatio: &pplModels.AspectRatio{
				Type:                 mapAspectRatioType(params.Mode),
				WidthRatio:           params.WidthRatio,
				HeightRatio:          params.HeightRatio,
				RGB:                  rgb,
				BlurSigma:            params.BlurSigma,
				BlurMarginLeft:       params.BlurMarginLeft,
				BlurMarginTop:        params.BlurMarginTop,
				BlurHorizontalCenter: params.BlurHorizontalCenter,
				BlurVerticalCenter:   params.BlurVerticalCenter,
				BlurApproximate:      params.BlurApproximate,
			},
		}, nil
	case string(pplModels.ProcessTypeRotate):
		var params rotateRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeRotate,
			Rotate: &pplModels.Rotate{
				Angle: params.Angle,
			},
		}, nil
	case string(pplModels.ProcessTypeBlur):
		var params blurRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeBlur,
			Blur: &pplModels.Blur{
				Sigma:       params.Sigma,
				Approximate: params.Approximate,
			},
		}, nil
	case string(pplModels.ProcessTypeRound):
		var params roundRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeRound,
			Round: &pplModels.Round{
				Circle: params.Circle,
				Type:   mapRoundType(params.Mode),
			},
		}, nil
	case string(pplModels.ProcessTypeColorSpace):
		var params colorSpaceRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeColorSpace,
			ColorSpace: &pplModels.ColorSpace{
				Brightness: params.Brightness,
				Contrast:   params.Contrast,
			},
		}, nil
	case string(pplModels.ProcessTypeTextWatermark):
		var params textWatermarkRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		rgb, err := parseHexColor(params.Color, true)
		if err != nil {
			return nil, fmt.Errorf("invalid text watermark color: %w", err)
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeTextWatermark,
			TextWatermark: &pplModels.TextWatermark{
				Text:             params.Text,
				RGB:              rgb,
				FontSize:         params.FontSize,
				Font:             params.Font,
				Dissolve:         params.Dissolve,
				Angle:            params.Angle,
				TextAlign:        mapAlign(params.TextAlign),
				PositionX:        params.PositionX,
				PositionY:        params.PositionY,
				HorizontalCenter: params.HorizontalCenter,
				VerticalCenter:   params.VerticalCenter,
				RelativePosition: params.RelativePosition,
				Replicate:        params.Replicate,
				HorizontalMargin: params.HorizontalMargin,
				VerticalMargin:   params.VerticalMargin,
				XCount:           params.XCount,
				YCount:           params.YCount,
				XTextRatio:       params.XTextRatio,
			},
		}, nil
	case string(pplModels.ProcessTypeImageWatermark):
		var params imageWatermarkRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		assetPath, err := resolveAsset(s.AssetField, s.AssetURL)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(assetPath) == "" {
			return nil, fmt.Errorf("missing watermark image")
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeImageWatermark,
			ImageWatermark: &pplModels.ImageWatermark{
				WatermarkURL:     assetPath,
				PositionX:        params.PositionX,
				PositionY:        params.PositionY,
				Dissolve:         params.Dissolve,
				HorizontalCenter: params.HorizontalCenter,
				VerticalCenter:   params.VerticalCenter,
				RelativePosition: params.RelativePosition,
				XRatio:           params.XRatio,
				YRatio:           params.YRatio,
			},
		}, nil
	case string(pplModels.ProcessTypeHybridWatermark):
		var params hybridWatermarkRequest
		if err := decodeStepParams(s.Params, &params); err != nil {
			return nil, err
		}
		assetPath, err := resolveAsset(s.AssetField, s.AssetURL)
		if err != nil {
			return nil, err
		}
		if strings.TrimSpace(assetPath) == "" {
			return nil, fmt.Errorf("missing hybrid watermark image")
		}
		rgb, err := parseHexColor(params.Color, true)
		if err != nil {
			return nil, fmt.Errorf("invalid hybrid watermark color: %w", err)
		}
		return &pplModels.FlowInfo{
			Type: pplModels.ProcessTypeHybridWatermark,
			HybridWatermark: &pplModels.HybridWatermark{
				WatermarkURL:     assetPath,
				Text:             params.Text,
				RGB:              rgb,
				FontSize:         params.FontSize,
				Font:             params.Font,
				Dissolve:         params.Dissolve,
				PositionX:        params.PositionX,
				PositionY:        params.PositionY,
				HorizontalCenter: params.HorizontalCenter,
				VerticalCenter:   params.VerticalCenter,
				RelativePosition: params.RelativePosition,
				Gap:              params.Gap,
				XRatio:           params.XRatio,
				TextAlign:        mapAlign(params.TextAlign),
				HybridAlign:      mapAlign(params.HybridAlign),
				Type:             mapHybridType(params.Mode),
			},
		}, nil
	default:
		return nil, fmt.Errorf("unsupported step type")
	}
}

func decodeStepParams(raw json.RawMessage, dest any) error {
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, dest); err != nil {
		return fmt.Errorf("invalid params: %w", err)
	}
	return nil
}

func (e exportRequest) toExportConfig() (vips.ExportConfig, error) {
	bg, err := parseVipsColor(e.BackgroundColor)
	if err != nil {
		return vips.ExportConfig{}, fmt.Errorf("invalid export background color: %w", err)
	}

	return vips.ExportConfig{
		Speed:          e.Speed,
		Interlace:      e.Interlace,
		Quality:        e.Quality,
		Lossless:       e.Lossless,
		Palette:        e.Palette,
		SmartSubSample: e.SmartSubSample,
		MaxSizeLimit:   e.MaxSizeLimit,
		StripMetadata:  e.StripMetadata,
		AutoRotate:     e.AutoRotate,
		Type:           mapImageType(e.Format),
		Background:     bg,
	}, nil
}

func parseHexColor(raw string, required bool) ([]int32, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		if required {
			return nil, fmt.Errorf("color is required")
		}
		return nil, nil
	}
	if strings.HasPrefix(value, "#") {
		value = value[1:]
	}
	if len(value) != 6 {
		return nil, fmt.Errorf("expected 6 hex digits")
	}

	var rgb []int32
	for i := 0; i < len(value); i += 2 {
		var channel int64
		_, err := fmt.Sscanf(value[i:i+2], "%02x", &channel)
		if err != nil {
			return nil, fmt.Errorf("invalid hex value")
		}
		rgb = append(rgb, int32(channel))
	}
	return rgb, nil
}

func parseVipsColor(raw string) (vips.Color, error) {
	rgb, err := parseHexColor(raw, false)
	if err != nil {
		return vips.Color{}, err
	}
	if len(rgb) != 3 {
		return vips.Color{}, nil
	}
	return vips.Color{
		R:     uint8(rgb[0]),
		G:     uint8(rgb[1]),
		B:     uint8(rgb[2]),
		Exist: true,
	}, nil
}

func mapResizeType(mode string) pplModels.ResizeType {
	switch mode {
	case "height":
		return pplModels.ResizeByHeight
	case "long-side":
		return pplModels.ResizeByLongSide
	case "short-side":
		return pplModels.ResizeByShortSide
	case "small-scale-side":
		return pplModels.ResizeBySmallScaleSide
	case "big-scale-side":
		return pplModels.ResizeByBigScaleSide
	case "force":
		return pplModels.ResizeForce
	case "scale-ratio":
		return pplModels.ResizeByScaleRatio
	default:
		return pplModels.ResizeByWidth
	}
}

func mapAspectRatioType(mode string) pplModels.AspectRatioType {
	switch mode {
	case "add-background":
		return pplModels.AspectRatioAddBackGround
	case "blur-background":
		return pplModels.AspectRatioGaussianBlurAsBack
	case "smart-crop":
		return pplModels.AspectRatioSmartCrop
	default:
		return pplModels.AspectRatioCenterCrop
	}
}

func mapRoundType(mode string) pplModels.RoundType {
	switch mode {
	case "in-circle":
		return pplModels.InCircleRoundType
	default:
		return pplModels.RectRoundType
	}
}

func mapAlign(mode string) pplModels.Align {
	switch mode {
	case "center":
		return pplModels.Center
	case "right":
		return pplModels.Right
	default:
		return pplModels.Left
	}
}

func mapHybridType(mode string) pplModels.HybridWatermarkType {
	switch mode {
	case "text-right-image-left":
		return pplModels.TextRightImgLeft
	case "text-top-image-bottom":
		return pplModels.TextTopImgBottom
	case "text-bottom-image-top":
		return pplModels.TextBottomImgTop
	case "text-in-image":
		return pplModels.TextEmbedInImg
	default:
		return pplModels.TextLeftImgRight
	}
}

func mapImageType(format string) vips.ImageType {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "", "keep":
		return vips.UNKNOWN
	case "jpeg", "jpg":
		return vips.JPEG
	case "png":
		return vips.PNG
	case "webp":
		return vips.WEBP
	case "tiff", "tif":
		return vips.TIFF
	case "gif":
		return vips.GIF
	case "bmp":
		return vips.BMP
	case "heif", "heic":
		return vips.HEIF
	case "avif":
		return vips.AVIF
	default:
		return vips.UNKNOWN
	}
}

func imageTypeName(t vips.ImageType) string {
	switch t {
	case vips.JPEG:
		return "jpeg"
	case vips.PNG:
		return "png"
	case vips.WEBP:
		return "webp"
	case vips.TIFF:
		return "tiff"
	case vips.GIF:
		return "gif"
	case vips.BMP:
		return "bmp"
	case vips.HEIF:
		return "heif"
	case vips.AVIF:
		return "avif"
	default:
		return ""
	}
}

func mimeTypeForImage(t vips.ImageType) string {
	switch t {
	case vips.JPEG:
		return "image/jpeg"
	case vips.PNG:
		return "image/png"
	case vips.WEBP:
		return "image/webp"
	case vips.TIFF:
		return "image/tiff"
	case vips.GIF:
		return "image/gif"
	case vips.BMP:
		return "image/bmp"
	case vips.HEIF:
		return "image/heif"
	case vips.AVIF:
		return "image/avif"
	default:
		return "application/octet-stream"
	}
}
