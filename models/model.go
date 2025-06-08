package models

import "github.com/hpsyche/image-process-ppl/vips"

// ImageInfo represents the binary data and metadata of an image
type ImageInfo struct {
	Data     []byte     // image binary data
	Metadata *ImageMeta // image metadata
}

// ImageMeta represents the metadata information of an image
type ImageMeta struct {
	Width  int            // image width in pixels
	Height int            // image height in pixels
	Size   int            // image size in bytes
	Format vips.ImageType // image format
}

// ImageProcessInfo represents the processing flow and export configuration of an image
type ImageProcessInfo struct {
	FlowInfos []*FlowInfo       // list of processing flow information
	Export    vips.ExportConfig // export configuration
}

// FlowInfo represents the configuration information of a single image processing flow node
type FlowInfo struct {
	Type            ProcessType      // processing type
	Rotate          *Rotate          // rotation parameters
	Crop            *Crop            // cropping parameters
	Round           *Round           // rounding parameters
	Resize          *Resize          // resizing parameters
	AspectRatio     *AspectRatio     // aspect ratio parameters
	Blur            *Blur            // blur parameters
	ColorSpace      *ColorSpace      // color space parameters
	TextWatermark   *TextWatermark   // text watermark parameters
	ImageWatermark  *ImageWatermark  // image watermark parameters
	HybridWatermark *HybridWatermark // hybrid watermark parameters
}

// ColorSpace represents brightness and contrast adjustment parameters
type ColorSpace struct {
	Brightness float64 // brightness
	Contrast   float64 // contrast
}

// HybridWatermark represents hybrid watermark (text + image) parameters
type HybridWatermark struct {
	RelativePosition bool                // whether the position is relative
	PositionX        int                 // watermark X coordinate
	PositionY        int                 // watermark Y coordinate
	HorizontalCenter bool                // whether to center horizontally
	VerticalCenter   bool                // whether to center vertically
	RGB              []int32             // text color
	Text             string              // watermark text content
	Dissolve         float32             // transparency
	FontSize         int                 // font size
	Font             string              // font
	TextAlign        Align               // text alignment
	WatermarkURL     string              // image watermark URL
	Gap              int                 // gap between text and image
	XRatio           int                 // X-axis scaling ratio
	HybridAlign      Align               // hybrid watermark alignment
	Type             HybridWatermarkType // hybrid watermark type
}

// HybridWatermarkType represents the type of hybrid watermark
type HybridWatermarkType int32

const (
	UnknownHybridWatermarkType HybridWatermarkType = 0 // unknown type
	TextLeftImgRight           HybridWatermarkType = 1 // text left, image right
	TextRightImgLeft           HybridWatermarkType = 2 // text right, image left
	TextTopImgBottom           HybridWatermarkType = 3 // text top, image bottom
	TextBottomImgTop           HybridWatermarkType = 4 // text bottom, image top
	TextEmbedInImg             HybridWatermarkType = 5 // text embedded in image
)

// ImageWatermark represents image watermark parameters
type ImageWatermark struct {
	RelativePosition bool    // whether the position is relative
	PositionX        int     // watermark X coordinate
	PositionY        int     // watermark Y coordinate
	WatermarkURL     string  // watermark image URL
	Dissolve         float32 // transparency
	HorizontalCenter bool    // whether to center horizontally
	VerticalCenter   bool    // whether to center vertically
	XRatio           int     // X-axis scaling ratio
	YRatio           int     // Y-axis scaling ratio
}

// AspectRatio represents aspect ratio processing parameters
type AspectRatio struct {
	Type                 AspectRatioType // processing type
	WidthRatio           int             // width ratio
	HeightRatio          int             // height ratio
	RGB                  []int32         // background color
	BlurSigma            int             // Gaussian blur sigma
	BlurMarginLeft       int             // blur left margin
	BlurMarginTop        int             // blur top margin
	BlurHorizontalCenter bool            // blur area horizontal center
	BlurVerticalCenter   bool            // blur area vertical center
	BlurApproximate      bool            // whether to approximate blur
}

// AspectRatioType represents the type of aspect ratio processing
type AspectRatioType int32

const (
	AspectRatioCenterCrop         AspectRatioType = 1 // center crop
	AspectRatioAddBackGround      AspectRatioType = 2 // add background
	AspectRatioGaussianBlurAsBack AspectRatioType = 3 // Gaussian blur background
	AspectRatioSmartCrop          AspectRatioType = 4 // smart crop
)

// TextWatermark represents text watermark parameters
type TextWatermark struct {
	RelativePosition bool    // whether the position is relative
	PositionX        int     // watermark X coordinate
	PositionY        int     // watermark Y coordinate
	RGB              []int32 // text color
	Text             string  // watermark text content
	Dissolve         float32 // transparency
	FontSize         int     // font size
	Font             string  // font
	HorizontalCenter bool    // whether to center horizontally
	VerticalCenter   bool    // whether to center vertically
	Replicate        bool    // whether to tile
	Angle            int     // rotation angle
	TextAlign        Align   // text alignment
	HorizontalMargin int     // horizontal margin
	VerticalMargin   int     // vertical margin
	XCount           int     // watermark horizontal count
	YCount           int     // watermark vertical count
	XTextRatio       int     // text X-axis scaling ratio
}

// Align represents alignment type
type Align int32

const (
	Left   Align = 0 // left alignment
	Center Align = 1 // center alignment
	Right  Align = 2 // right alignment
)

// Blur represents blur parameters
type Blur struct {
	Sigma       int  // standard deviation of normal distribution (must be greater than 0)
	Approximate bool // enable approximate blur mode
}

// Crop represents cropping parameters
type Crop struct {
	Width     int  // cropping width
	Height    int  // cropping height
	PositionX int  // cropping start X coordinate
	PositionY int  // cropping start Y coordinate
	Center    bool // whether to center crop
	SmartCrop bool // whether to smart crop
}

// Resize represents resizing parameters
type Resize struct {
	Type        ResizeType // resizing type
	CompareSize int        // comparison size
	Width       int        // target width
	Height      int        // target height
	Stretch     bool       // whether to stretch
	ScaleRatio  float32    // scaling ratio
	//RGB         []int32  // reserved field
}

// ResizeType represents the type of resizing
type ResizeType int32

const (
	ResizeByWidth          ResizeType = 1  // resize by width
	ResizeByHeight         ResizeType = 2  // resize by height
	ResizeByLongSide       ResizeType = 3  // resize by long side
	ResizeByShortSide      ResizeType = 4  // resize by short side
	ResizeBySmallScaleSide ResizeType = 5  // resize by small scale side
	ResizeByBigScaleSide   ResizeType = 6  // resize by big scale side
	ResizeForce            ResizeType = 7  // force resize
	ResizeByScaleRatio     ResizeType = 8  // resize by scale ratio
	ResizeFillBackground   ResizeType = 9  // resize with background fill
	ResizeByFileSize       ResizeType = 10 // resize by file size
)

// Rotate represents rotation parameters
type Rotate struct {
	Angle int // rotation angle
}

// Round represents rounding parameters
type Round struct {
	Circle int       // rounding radius
	Type   RoundType // rounding type
}

// RoundType represents the type of rounding
type RoundType int

const (
	InCircleRoundType RoundType = iota // inner circle rounding
	RectRoundType                      // rectangle rounding
)

// ProcessType represents the type of processing
type ProcessType string

const (
	ProcessTypeResize          ProcessType = "resize"           // resize
	ProcessTypeCrop            ProcessType = "crop"             // crop
	ProcessTypeAspectRatio     ProcessType = "aspect_ratio"     // aspect ratio
	ProcessTypeRotate          ProcessType = "rotate"           // rotate
	ProcessTypeBlur            ProcessType = "blur"             // blur
	ProcessTypeTextWatermark   ProcessType = "text_watermark"   // text watermark
	ProcessTypeImageWatermark  ProcessType = "image_watermark"  // image watermark
	ProcessTypeHybridWatermark ProcessType = "hybrid_watermark" // hybrid watermark
	ProcessTypeRound           ProcessType = "round"            // round
	ProcessTypeColorSpace      ProcessType = "color_space"      // color space
)
