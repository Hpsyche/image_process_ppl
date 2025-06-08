package vips

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// createTestImage creates a simple test image with specified dimensions
func createTestImage(width, height int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with a simple pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(x * 255 / width),
				G: uint8(y * 255 / height),
				B: 0,
				A: 255,
			})
		}
	}

	// Encode as PNG
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// createTestJPEG creates a JPEG test image
func createTestJPEG(width, height int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill with a simple pattern
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(x * 255 / width),
				G: uint8(y * 255 / height),
				B: 0,
				A: 255,
			})
		}
	}

	// Encode as JPEG
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func TestImageMeta(t *testing.T) {
	tests := []struct {
		name     string
		createFn func() ([]byte, error)
		width    int
		height   int
		imgType  ImageType
	}{
		{
			name:     "PNG Image",
			createFn: func() ([]byte, error) { return createTestImage(100, 200) },
			width:    100,
			height:   200,
			imgType:  PNG,
		},
		{
			name:     "JPEG Image",
			createFn: func() ([]byte, error) { return createTestJPEG(150, 250) },
			width:    150,
			height:   250,
			imgType:  JPEG,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test image
			imgData, err := tt.createFn()
			if err != nil {
				t.Fatalf("Failed to create test image: %v", err)
			}
			// Test Image.Meta method
			meta, err := NewImage(imgData).Meta()
			if err != nil {
				t.Fatalf("Image.Meta() error = %v", err)
			}
			if meta.Width != tt.width {
				t.Errorf("Image.Meta() width = %v, want %v", meta.Width, tt.width)
			}
			if meta.Height != tt.height {
				t.Errorf("Image.Meta() height = %v, want %v", meta.Height, tt.height)
			}
			if meta.Type != tt.imgType {
				t.Errorf("Image.Meta() type = %v, want %v", meta.Type, tt.imgType)
			}
		})
	}
}

func TestMetaWithInvalidData(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "Nil data",
			data: nil,
		},
		{
			name: "Empty data",
			data: []byte{},
		},
		{
			name: "Invalid image data",
			data: []byte{1, 2, 3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta, err := Meta(tt.data)
			if err == nil {
				t.Error("Meta() with invalid data should return error")
			}
			if meta.Width != 0 || meta.Height != 0 || meta.Type != UNKNOWN {
				t.Error("Meta() with invalid data should return zero values")
			}
		})
	}
}

func TestVipsRead(t *testing.T) {
	tests := []struct {
		name     string
		createFn func() ([]byte, error)
		imgType  ImageType
	}{
		{
			name:     "PNG Image",
			createFn: func() ([]byte, error) { return createTestImage(100, 200) },
			imgType:  PNG,
		},
		{
			name:     "JPEG Image",
			createFn: func() ([]byte, error) { return createTestJPEG(150, 250) },
			imgType:  JPEG,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test image
			imgData, err := tt.createFn()
			if err != nil {
				t.Fatalf("Failed to create test image: %v", err)
			}

			// Test vipsRead
			img, imgType, err := vipsRead(imgData)
			if err != nil {
				t.Fatalf("vipsRead() error = %v", err)
			}
			if img == nil {
				t.Error("vipsRead() should not return nil image")
			}
			if imgType != tt.imgType {
				t.Errorf("vipsRead() type = %v, want %v", imgType, tt.imgType)
			}
		})
	}
}

func TestVipsReadWithInvalidData(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{
			name: "Nil data",
			data: nil,
		},
		{
			name: "Empty data",
			data: []byte{},
		},
		{
			name: "Invalid image data",
			data: []byte{1, 2, 3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, imgType, err := vipsRead(tt.data)
			if err == nil {
				t.Error("vipsRead() with invalid data should return error")
			}
			if imgType != UNKNOWN {
				t.Errorf("vipsRead() type = %v, want %v", imgType, UNKNOWN)
			}
		})
	}
}
