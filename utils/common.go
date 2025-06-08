package utils

// GetDPIByFontSize converts font size to DPI (Dots Per Inch) using an empirical formula
// The formula is based on practical experience to achieve good text rendering quality:
// - Base DPI: 30 (minimum DPI for readable text)
// - Scale factor: 5 (multiplier for font size to maintain proportional scaling)
// - Default font size: 12 (standard default when input is 0)
func GetDPIByFontSize(fontsize int) int {
	if fontsize == 0 {
		fontsize = 12
	}
	return 30 + fontsize*5
}
