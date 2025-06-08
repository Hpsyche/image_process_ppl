package vips

import (
	"os"
	"testing"
)

const testImg = "/Users/zihao.fu/Pictures/img_test/lena.jpg"

func getData() ([]byte, error) {
	return os.ReadFile(testImg)
}

func TestProcess(t *testing.T) {
	// Load test image
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}
	// Decode image
	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()
	buf, err := vipsInfo.Resize(500, 500).Blur(1, true).Save(ExportConfig{
		Type: JPEG,
	})
	if err != nil {
		t.Fatalf("Failed to process image: %v", err)
	}
	outputPath := "processed_test.jpg"
	err = os.WriteFile(outputPath, buf, 0644)
	if err != nil {
		t.Fatalf("Failed to write processed image to file: %v", err)
	}
}

func TestDecode(t *testing.T) {
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()

	if vipsInfo.Meta.Width <= 0 || vipsInfo.Meta.Height <= 0 {
		t.Errorf("Invalid image dimensions: width=%d, height=%d", vipsInfo.Meta.Width, vipsInfo.Meta.Height)
	}
}

func TestRotate(t *testing.T) {
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()

	originalWidth := vipsInfo.Meta.Width
	originalHeight := vipsInfo.Meta.Height

	// Test 90-degree rotation
	rotated := vipsInfo.Rotate(Angle(90))
	if rotated.Error != nil {
		t.Fatalf("Failed to rotate image: %v", rotated.Error)
	}

	// After 90-degree rotation, width and height should be swapped
	if rotated.Meta.Width != originalHeight || rotated.Meta.Height != originalWidth {
		t.Errorf("Invalid dimensions after rotation: got width=%d, height=%d, want width=%d, height=%d",
			rotated.Meta.Width, rotated.Meta.Height, originalHeight, originalWidth)
	}
}

func TestResize(t *testing.T) {
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()

	targetWidth := 300
	targetHeight := 200

	resized := vipsInfo.Resize(targetWidth, targetHeight)
	if resized.Error != nil {
		t.Fatalf("Failed to resize image: %v", resized.Error)
	}

	if resized.Meta.Width != targetWidth || resized.Meta.Height != targetHeight {
		t.Errorf("Invalid dimensions after resize: got width=%d, height=%d, want width=%d, height=%d",
			resized.Meta.Width, resized.Meta.Height, targetWidth, targetHeight)
	}
}

func TestBlur(t *testing.T) {
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()

	sigma := 5
	blurred := vipsInfo.Blur(sigma, true)
	if blurred.Error != nil {
		t.Fatalf("Failed to blur image: %v", blurred.Error)
	}

	// Save the blurred image to verify visually
	buf, err := blurred.Save(ExportConfig{
		Type: JPEG,
	})
	if err != nil {
		t.Fatalf("Failed to save blurred image: %v", err)
	}

	err = os.WriteFile("blurred_test.jpg", buf, 0644)
	if err != nil {
		t.Fatalf("Failed to write blurred image: %v", err)
	}
}

func TestCrop(t *testing.T) {
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()

	cropConfig := CropConfig{
		Left:   100,
		Top:    100,
		Width:  200,
		Height: 200,
	}

	cropped := vipsInfo.Crop(cropConfig)
	if cropped.Error != nil {
		t.Fatalf("Failed to crop image: %v", cropped.Error)
	}

	if cropped.Meta.Width != cropConfig.Width || cropped.Meta.Height != cropConfig.Height {
		t.Errorf("Invalid dimensions after crop: got width=%d, height=%d, want width=%d, height=%d",
			cropped.Meta.Width, cropped.Meta.Height, cropConfig.Width, cropConfig.Height)
	}
}

func TestColorSpace(t *testing.T) {
	data, err := getData()
	if err != nil {
		t.Fatalf("Failed to read test image: %v", err)
	}

	vipsInfo, err := Decode(data)
	if err != nil {
		t.Fatalf("Failed to decode image: %v", err)
	}
	defer vipsInfo.Clear()

	brightness := 1.2
	contrast := 1.5

	adjusted := vipsInfo.ColorSpace(brightness, contrast)
	if adjusted.Error != nil {
		t.Fatalf("Failed to adjust colorspace: %v", adjusted.Error)
	}

	// Save the adjusted image to verify visually
	buf, err := adjusted.Save(ExportConfig{
		Type: JPEG,
	})
	if err != nil {
		t.Fatalf("Failed to save adjusted image: %v", err)
	}

	err = os.WriteFile("colorspace_test.jpg", buf, 0644)
	if err != nil {
		t.Fatalf("Failed to write adjusted image: %v", err)
	}
}
