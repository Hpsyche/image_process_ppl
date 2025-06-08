package utils

import "errors"

var (
	ErrParseImageMeta       = errors.New("parse image meta error")
	ErrUnknownImageType     = errors.New("unknown image type")
	ErrNilProcessJob        = errors.New("nil process job")
	ErrDownloadImage        = errors.New("download image error")
	ErrUnsupportedImageType = errors.New("unsupported image output type")
	ErrInvalidParam         = errors.New("invalid param")
)
