package vips

import (
	"bytes"
	"encoding/binary"
)

// autoRotateTransform mirrors libvips' EXIF orientation mapping so callers can
// normalize buffer-loaded JPEGs before entering the main processing pipeline.
func autoRotateTransform(buf []byte) (angle Angle, flipHorizontal bool, ok bool) {
	orientation, ok := jpegEXIFOrientation(buf)
	if !ok {
		return D0, false, false
	}

	switch orientation {
	case 2:
		return D0, true, true
	case 3:
		return D180, false, true
	case 4:
		return D180, true, true
	case 5:
		return D90, true, true
	case 6:
		return D90, false, true
	case 7:
		return D270, true, true
	case 8:
		return D270, false, true
	default:
		return D0, false, true
	}
}

// jpegEXIFOrientation scans JPEG APP1 segments and extracts the EXIF orientation tag
// without fully decoding the image.
func jpegEXIFOrientation(buf []byte) (uint16, bool) {
	if len(buf) < 4 || buf[0] != 0xFF || buf[1] != 0xD8 {
		return 0, false
	}

	for offset := 2; offset+4 <= len(buf); {
		if buf[offset] != 0xFF {
			offset++
			continue
		}

		marker := buf[offset+1]
		offset += 2

		switch {
		case marker == 0xD9 || marker == 0xDA:
			return 0, false
		case marker == 0x01 || (marker >= 0xD0 && marker <= 0xD7):
			continue
		}

		if offset+2 > len(buf) {
			return 0, false
		}
		segmentLength := int(binary.BigEndian.Uint16(buf[offset : offset+2]))
		if segmentLength < 2 || offset+segmentLength > len(buf) {
			return 0, false
		}

		segment := buf[offset+2 : offset+segmentLength]
		if marker == 0xE1 && len(segment) >= 6 && bytes.Equal(segment[:6], []byte("Exif\x00\x00")) {
			return tiffOrientation(segment[6:])
		}

		offset += segmentLength
	}

	return 0, false
}

// tiffOrientation reads the orientation entry from the embedded TIFF payload
// inside the EXIF block.
func tiffOrientation(tiff []byte) (uint16, bool) {
	if len(tiff) < 8 {
		return 0, false
	}

	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, false
	}

	if order.Uint16(tiff[2:4]) != 0x2A {
		return 0, false
	}

	ifd0Offset := int(order.Uint32(tiff[4:8]))
	if ifd0Offset < 8 || ifd0Offset+2 > len(tiff) {
		return 0, false
	}

	entryCount := int(order.Uint16(tiff[ifd0Offset : ifd0Offset+2]))
	entriesOffset := ifd0Offset + 2
	for idx := 0; idx < entryCount; idx++ {
		entryOffset := entriesOffset + idx*12
		if entryOffset+12 > len(tiff) {
			return 0, false
		}

		if order.Uint16(tiff[entryOffset:entryOffset+2]) != 0x0112 {
			continue
		}
		if order.Uint16(tiff[entryOffset+2:entryOffset+4]) != 3 {
			return 0, false
		}
		if order.Uint32(tiff[entryOffset+4:entryOffset+8]) != 1 {
			return 0, false
		}
		return order.Uint16(tiff[entryOffset+8 : entryOffset+10]), true
	}

	return 0, false
}
