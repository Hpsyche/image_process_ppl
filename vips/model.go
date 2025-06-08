package vips

/*
#cgo pkg-config: vips
#include "vips/vips.h"
*/
import "C"

const (
	jpegChromaSubSample   = "jpeg-chroma-subsample"
	blurApproximateSize   = 100
	watermarkFont         = "sans 10"
	SizeLimitValueMinimum = 4096
	defaultAVIFSpeed      = 8
	minQuality            = 10
)

type TextWatermarkConfig struct {
	Left             int
	Top              int
	Text             string
	Font             string
	Width            int
	DPI              int
	MarginLeft       int
	MarginTop        int
	XCount           int
	YCount           int
	XTextRatio       int
	Opacity          float32
	Rotation         float32
	NoReplicate      bool
	HorizontalCenter bool
	VerticalCenter   bool
	RelativePosition bool
	TextAlign        Align
	Background       Color
}

type vipsWatermarkTextOptions struct {
	Text *C.char
	Font *C.char
}

type vipsWatermarkOptions struct {
	Left             C.int
	Top              C.int
	Width            C.int
	DPI              C.int
	MarginLeft       C.int
	MarginTop        C.int
	XCount           C.int
	YCount           C.int
	XTextRatio       C.int
	NoReplicate      C.int
	Opacity          C.float
	Rotation         C.float
	HorizontalCenter C.int
	VerticalCenter   C.int
	TextAlign        C.VipsAlign
	Background       [3]C.double
	RelativePosition C.int
}

type vipsWatermarkImageOptions struct {
	Left             C.int
	Top              C.int
	Opacity          C.float
	HorizontalCenter C.int
	VerticalCenter   C.int
	XRatio           C.int
	YRatio           C.int
	RelativePosition C.int
}

type SupportedImageType struct {
	Load bool
	Save bool
}

type ImageMeta struct {
	Width  int
	Height int
	Type   ImageType
}

type VipsInfo struct {
	Data       []byte
	Image      *C.VipsImage
	Meta       ImageMeta
	Error      error
	HasCleaned bool
}

type CropConfig struct {
	Top       int
	Left      int
	Width     int
	Height    int
	SmartCrop bool
}

type AddBlurBGConfig struct {
	Width           int
	Height          int
	MarginLeft      int
	MarginTop       int
	BlurSigma       int
	BlurApproximate bool
}

type WatermarkImageConfig struct {
	Left             int
	Top              int
	Buf              []byte
	Opacity          float32
	HorizontalCenter bool
	VerticalCenter   bool
	XRatio           int
	YRatio           int
	RelativePosition bool
}

type vipsHybridWatermarkOptions struct {
	Text             *C.char
	Font             *C.char
	TextAlign        C.VipsAlign
	DPI              C.int
	Opacity          C.float
	Left             C.int
	Top              C.int
	HorizontalCenter C.int
	VerticalCenter   C.int
	PositionType     C.int
	Gap              C.int
	XRatio           C.int
	HybridAlign      C.VipsAlign
	RelativePosition C.int
}

type HybridWatermarkConfig struct {
	Text             string
	TextColor        Color
	Font             string
	TextAlign        Align
	DPI              int
	Opacity          float32
	Buf              []byte
	Left             int
	Top              int
	HorizontalCenter bool
	VerticalCenter   bool
	PositionType     HybridWatermarkType
	Gap              int
	XRatio           int
	HybridAlign      Align
	RelativePosition bool
}

type HybridWatermarkType int

const (
	UnknownHybridWatermarkType HybridWatermarkType = iota
	TextLeftImgRight
	TextRightImgLeft
	TextTopImgBottom
	TextBottomImgTop
	TextEmbedInImg
)

type ExportConfig struct {
	Speed          int       // Speed of processing
	Interlace      bool      // Whether to convert to progressive JPEG
	Quality        int       // Quality for lossy compression
	Lossless       bool      // Whether to enable lossless compression
	Palette        bool      // Whether to convert to palette format (for PNG)
	SmartSubSample bool      // Whether to enable high-quality chroma subsampling (for WEBP)
	MaxSizeLimit   int       // Maximum file size after processing (in bytes)
	StripMetadata  bool      // Whether to strip metadata information
	AutoRotate     bool      // Whether to auto-rotate the image
	Type           ImageType // Target image format for encoding
	Background     Color     // Background color when converting alpha channel to 3-channel image
}

type Color struct {
	R, G, B uint8
	Exist   bool
}

type Align int

const (
	// AlignLow align low coordinate edge
	AlignLow Align = C.VIPS_ALIGN_LOW
	// AlignCenter align centre
	AlignCenter = C.VIPS_ALIGN_CENTRE
	// AlignHigh align high coordinate edge
	AlignHigh = C.VIPS_ALIGN_HIGH
)

type Angle int

const (
	// D0 represents the rotation angle 0 degrees.
	D0 Angle = 0
	// D45 represents the rotation angle 45 degrees.
	D45 Angle = 45
	// D90 represents the rotation angle 90 degrees.
	D90 Angle = 90
	// D135 represents the rotation angle 135 degrees.
	D135 Angle = 135
	// D180 represents the rotation angle 180 degrees.
	D180 Angle = 180
	// D235 represents the rotation angle 235 degrees.
	D235 Angle = 235
	// D270 represents the rotation angle 270 degrees.
	D270 Angle = 270
	// D315 represents the rotation angle 315 degrees.
	D315 Angle = 315
)

// Interpretation represents the image interpretation type.
// See: https://libvips.github.io/libvips/API/current/VipsImage.html#VipsInterpretation
type Interpretation int

const (
	// InterpretationError points to the libvips interpretation error type.
	InterpretationError Interpretation = C.VIPS_INTERPRETATION_ERROR
	// InterpretationMultiband points to its libvips interpretation equivalent type.
	InterpretationMultiband Interpretation = C.VIPS_INTERPRETATION_MULTIBAND
	// InterpretationBW points to its libvips interpretation equivalent type.
	InterpretationBW Interpretation = C.VIPS_INTERPRETATION_B_W
	// InterpretationCMYK points to its libvips interpretation equivalent type.
	InterpretationCMYK Interpretation = C.VIPS_INTERPRETATION_CMYK
	// InterpretationRGB points to its libvips interpretation equivalent type.
	InterpretationRGB Interpretation = C.VIPS_INTERPRETATION_RGB
	// InterpretationSRGB points to its libvips interpretation equivalent type.
	InterpretationSRGB Interpretation = C.VIPS_INTERPRETATION_sRGB
	// InterpretationRGB16 points to its libvips interpretation equivalent type.
	InterpretationRGB16 Interpretation = C.VIPS_INTERPRETATION_RGB16
	// InterpretationGREY16 points to its libvips interpretation equivalent type.
	InterpretationGREY16 Interpretation = C.VIPS_INTERPRETATION_GREY16
	// InterpretationScRGB points to its libvips interpretation equivalent type.
	InterpretationScRGB Interpretation = C.VIPS_INTERPRETATION_scRGB
	// InterpretationLAB points to its libvips interpretation equivalent type.
	InterpretationLAB Interpretation = C.VIPS_INTERPRETATION_LAB
	// InterpretationXYZ points to its libvips interpretation equivalent type.
	InterpretationXYZ Interpretation = C.VIPS_INTERPRETATION_XYZ
)

type SubSample int

const (
	SubSampleAuto SubSample = C.VIPS_FOREIGN_SUBSAMPLE_AUTO
	SubSampleOn   SubSample = C.VIPS_FOREIGN_SUBSAMPLE_ON
	SubSampleOff  SubSample = C.VIPS_FOREIGN_SUBSAMPLE_OFF
)
