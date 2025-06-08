package vips

import (
	"strings"
	"sync"
)

type ImageType int

const (
	// UNKNOWN represents an unknow image type value.
	UNKNOWN ImageType = iota
	// JPEG represents the JPEG image type.
	JPEG
	// WEBP represents the WEBP image type.
	WEBP
	// PNG represents the PNG image type.
	PNG
	// TIFF represents the TIFF image type.
	TIFF
	// GIF represents the GIF image type.
	GIF
	// PDF represents the PDF type.
	PDF
	// SVG represents the SVG image type.
	SVG
	// MAGICK represents the libmagick compatible genetic image type.
	MAGICK
	// HEIF represents the HEIC/HEIF/HVEC image type
	HEIF
	// AVIF represents the AVIF image type.
	AVIF
	// BMP represents the BMP image type.
	BMP
)

var ImageTypes = map[ImageType]string{
	JPEG:   "jpeg",
	PNG:    "png",
	WEBP:   "webp",
	TIFF:   "tiff",
	GIF:    "gif",
	PDF:    "pdf",
	SVG:    "svg",
	MAGICK: "magick",
	HEIF:   "heif",
	AVIF:   "avif",
	BMP:    "bmp",
}

func vipsImageType(buf []byte) ImageType {
	if len(buf) < 12 {
		return UNKNOWN
	}
	if goImgType := goImgDecodeImageType(buf); goImgType != UNKNOWN {
		return goImgType
	}
	if isTypeSupported(PDF) && buf[0] == 0x25 && buf[1] == 0x50 && buf[2] == 0x44 && buf[3] == 0x46 {
		return PDF
	}
	if isTypeSupported(SVG) && isSVGImage(buf) {
		return SVG
	}
	if isTypeSupported(MAGICK) && strings.HasSuffix(readImageType(buf), "MagickBuffer") {
		return MAGICK
	}
	supportHEIF := isTypeSupported(HEIF)
	if supportHEIF && buf[4] == 0x66 && buf[5] == 0x74 && buf[6] == 0x79 && buf[7] == 0x70 &&
		buf[8] == 0x68 && buf[9] == 0x65 && buf[10] == 0x69 && buf[11] == 0x63 {
		// This is a HEIC file, ftypheic
		return HEIF
	}
	if supportHEIF && buf[4] == 0x66 && buf[5] == 0x74 && buf[6] == 0x79 && buf[7] == 0x70 &&
		buf[8] == 0x6d && buf[9] == 0x69 && buf[10] == 0x66 && buf[11] == 0x31 {
		// This is a HEIF file, ftypmif1
		return HEIF
	}
	if supportHEIF && buf[4] == 0x66 && buf[5] == 0x74 && buf[6] == 0x79 && buf[7] == 0x70 &&
		buf[8] == 0x6d && buf[9] == 0x73 && buf[10] == 0x66 && buf[11] == 0x31 {
		// This is a HEIFS file, ftypmsf1
		return HEIF
	}
	if supportHEIF && buf[4] == 0x66 && buf[5] == 0x74 && buf[6] == 0x79 && buf[7] == 0x70 &&
		buf[8] == 0x68 && buf[9] == 0x65 && buf[10] == 0x69 && buf[11] == 0x73 {
		// This is a HEIFS file, ftypheis
		return HEIF
	}
	if supportHEIF && buf[4] == 0x66 && buf[5] == 0x74 && buf[6] == 0x79 && buf[7] == 0x70 &&
		buf[8] == 0x68 && buf[9] == 0x65 && buf[10] == 0x76 && buf[11] == 0x63 {
		// This is a HEIFS file, ftyphevc
		return HEIF
	}
	if supportHEIF && buf[4] == 0x66 && buf[5] == 0x74 && buf[6] == 0x79 && buf[7] == 0x70 &&
		buf[8] == 0x61 && buf[9] == 0x76 && buf[10] == 0x69 && buf[11] == 0x66 {
		return AVIF
	}

	return UNKNOWN
}

func goImgDecodeImageType(buf []byte) ImageType {
	if len(buf) < 12 {
		return UNKNOWN
	}
	if buf[0] == 0xFF && buf[1] == 0xD8 && buf[2] == 0xFF {
		return JPEG
	}
	if isTypeSupported(GIF) && buf[0] == 0x47 && buf[1] == 0x49 && buf[2] == 0x46 {
		return GIF
	}
	if buf[0] == 0x89 && buf[1] == 0x50 && buf[2] == 0x4E && buf[3] == 0x47 {
		return PNG
	}
	if isTypeSupported(TIFF) &&
		((buf[0] == 0x49 && buf[1] == 0x49 && buf[2] == 0x2A && buf[3] == 0x0) ||
			(buf[0] == 0x4D && buf[1] == 0x4D && buf[2] == 0x0 && buf[3] == 0x2A)) {
		return TIFF
	}
	if isTypeSupported(WEBP) && buf[8] == 0x57 && buf[9] == 0x45 && buf[10] == 0x42 && buf[11] == 0x50 {
		return WEBP
	}
	if isTypeSupported(BMP) && buf[0] == 0x42 && buf[1] == 0x4D {
		return BMP
	}
	return UNKNOWN
}

func isTypeSupported(t ImageType) bool {
	_, ok := ImageTypes[t]
	return ok && isImageTypeSupportedByVips(t).Load
}

var (
	imageTypeDetectMutex = &sync.RWMutex{}
	supportedImageTypes  = map[ImageType]SupportedImageType{}
)

func isImageTypeSupportedByVips(t ImageType) SupportedImageType {
	imageTypeDetectMutex.RLock()

	// Discover supported image types and cache the result
	itShouldDiscover := len(supportedImageTypes) == 0
	if itShouldDiscover {
		imageTypeDetectMutex.RUnlock()
		discoverSupportedImageTypes()
	}

	// Check if image type is actually supported
	supported, ok := supportedImageTypes[t]
	if !itShouldDiscover {
		imageTypeDetectMutex.RUnlock()
	}

	if ok {
		return supported
	}
	return SupportedImageType{Load: false, Save: false}
}

func discoverSupportedImageTypes() {
	imageTypeDetectMutex.Lock()
	for imageType := range ImageTypes {
		supportedImageTypes[imageType] = SupportedImageType{
			Load: isTypeSupportedLoad(imageType),
			Save: isTypeSupportedSave(imageType),
		}
	}
	imageTypeDetectMutex.Unlock()
}
