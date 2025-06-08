package vips

type SaveOptions struct {
	OriType           ImageType
	Height            int
	Width             int
	AreaHeight        int
	AreaWidth         int
	Top               int
	Left              int
	Quality           int
	Compression       int
	Crop              bool
	Embed             bool
	Force             bool
	Interlace         bool
	StripMetadata     bool
	Trim              bool
	Lossless          bool
	Rotate            Angle
	FillBackGround    Color // Used when scaling fill
	Background        Color // Used when filling the Alpha channel
	Type              ImageType
	Interpretation    Interpretation
	Threshold         float64
	Gamma             float64
	Brightness        float64
	Contrast          float64
	Palette           bool
	SmartSubSample    bool
	Speed             int
	InCircleRadius    int
	RoundedRectRadius int
	JpegWhiteFill     bool
	AutoRotate        bool
	MaxSizeLimit      int
}

func getDefaultOption(convert ExportConfig) SaveOptions {
	opt := SaveOptions{
		Quality:        80,
		Compression:    6,
		Interpretation: InterpretationSRGB,
		MaxSizeLimit:   convert.MaxSizeLimit,
		AutoRotate:     convert.AutoRotate,
		StripMetadata:  convert.StripMetadata,
		Speed:          convert.Speed,
	}
	if opt.MaxSizeLimit > 0 && opt.MaxSizeLimit < SizeLimitValueMinimum {
		opt.MaxSizeLimit = SizeLimitValueMinimum
	}
	if convert.Type > 0 {
		opt.Type = convert.Type
	}
	if convert.Quality > 0 {
		opt.Quality = convert.Quality
	}
	if convert.Lossless {
		opt.Lossless = true
	}
	if convert.Palette {
		opt.Palette = true
	}
	if convert.SmartSubSample {
		opt.SmartSubSample = true
	}
	return opt
}

func (o *SaveOptions) fix(imgType ImageType) {
	if o.OriType == PNG && o.Type == JPEG {
		// PNG to JPG, default Alpha channel is white background
		o.JpegWhiteFill = true
	}
	if o.Type == AVIF && o.Speed == 0 {
		o.Speed = defaultAVIFSpeed
	}
	if o.Type == 0 {
		o.Type = imgType
	}
}

func (o *SaveOptions) canDoQualityCompress() bool {
	switch o.Type {
	case JPEG:
		return true
	case PNG:
		return o.Palette
	case WEBP, HEIF, AVIF:
		return !o.Lossless
	default:
	}
	return false
}
