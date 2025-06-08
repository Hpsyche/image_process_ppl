package vips

/*
#cgo pkg-config: vips
#include "vips/vips.h"
*/
import "C"
import (
	"bytes"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	"golang.org/x/image/webp"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
)

type Image struct {
	buffer []byte
}

func NewImage(buf []byte) *Image {
	return &Image{buf}
}

func (i *Image) Meta() (ImageMeta, error) {
	return Meta(i.buffer)
}

func Meta(buf []byte) (ImageMeta, error) {
	// fast path, use golang std lib to decode header only.
	// use fixed decoder mapping to prevent side effect of custom decoder.
	// (e.g. for vector graphics, different implementations can handle size differently)
	var decodeConfig func(io.Reader) (image.Config, error)
	imageType := goImgDecodeImageType(buf)
	switch imageType {
	case JPEG:
		decodeConfig = jpeg.DecodeConfig
	case PNG:
		decodeConfig = png.DecodeConfig
	case TIFF:
		decodeConfig = tiff.DecodeConfig
	case GIF:
		decodeConfig = gif.DecodeConfig
	case WEBP:
		decodeConfig = webp.DecodeConfig
	case BMP:
		decodeConfig = bmp.DecodeConfig
	default:
	}
	if decodeConfig != nil {
		if header, err := decodeConfig(bytes.NewReader(buf)); err == nil {
			return ImageMeta{
				Width:  header.Width,
				Height: header.Height,
				Type:   imageType,
			}, nil
		}
	}

	// fallback to use libvips which supports more types.
	defer C.vips_thread_shutdown()

	img, imgType, err := vipsRead(buf)
	if err != nil {
		return ImageMeta{}, err
	}
	defer C.g_object_unref(C.gpointer(img))

	return ImageMeta{
		Width:  int(img.Xsize),
		Height: int(img.Ysize),
		Type:   imgType,
	}, nil
}

func vipsRead(buf []byte) (*C.VipsImage, ImageType, error) {
	return vipsReadInternal(buf, UNKNOWN)
}
