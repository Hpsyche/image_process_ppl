package vips

/*
#cgo pkg-config: vips
#include "vips.h"
*/
import "C"
import (
	"errors"
	"fmt"
	"runtime"
	"strings"
	"unsafe"

	"github.com/hpsyche/image-process-ppl/utils"
)

func init() {
	Initialize()
}

// Initialize is used to explicitly start libvips in thread-safe way.
// Only call this function if you have previously turned off libvips.
func Initialize() {
	if C.VIPS_MAJOR_VERSION <= 7 && C.VIPS_MINOR_VERSION < 40 {
		panic("unsupported libvips version!")
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cName := C.CString("image-process-ppl")
	defer C.free(unsafe.Pointer(cName))

	err := C.vips_init(cName)
	if err != 0 {
		panic("unable to start vips!")
	}

	// Disable libvips cache. Since processing pipeline is fine tuned, we won't get much profit from it.
	// Enabled cache can cause SIGSEGV on Musl-based systems like Alpine.
	C.vips_cache_set_max_mem(0)
	C.vips_cache_set_max(0)
	C.vips_concurrency_set(1)
	// Vector calculations cause SIGSEGV sometimes when working with JPEG.
	// It's better to disable it since profit it quite small
	C.vips_vector_set_enabled(0)

	C.vips_var_init()
}

// vipsReadInternal reads an image buffer and returns a VipsImage pointer, image type and error
func vipsReadInternal(buf []byte, targetType ImageType) (*C.VipsImage, ImageType, error) {
	var img *C.VipsImage
	imageType := vipsImageType(buf)

	if imageType == UNKNOWN {
		return nil, UNKNOWN, utils.ErrUnknownImageType
	}
	if imageType == SVG {
		buf = SVGRootVarCompatible(buf)
	}

	length := C.size_t(len(buf))
	imageBuf := unsafe.Pointer(&buf[0])

	var getAnimationFirstFrame bool
	if targetType != UNKNOWN && imageType == GIF && !supportAnimation(targetType) {
		// when converting the format,
		// if the original image is a GIF and the target image does not support animated images,
		// only extract the first frame
		getAnimationFirstFrame = true
	}
	err := C.vips_init_image(imageBuf, length, C.int(imageType), &img, C.int(boolToInt(getAnimationFirstFrame)))
	if err != 0 {
		return nil, UNKNOWN, catchVipsError()
	}

	return img, imageType, nil
}

func supportAnimation(imgType ImageType) bool {
	return imgType == GIF || imgType == WEBP || imgType == HEIF || imgType == AVIF
}

// saveImage saves the image with quality optimization to meet size requirements
func saveImage(image *C.VipsImage, o SaveOptions) ([]byte, error) {
	defer C.g_object_unref(C.gpointer(image))
	var tryCount int
	for {
		// Finally get the resultant buffer
		resData, err := vipsSave(image, o)
		if err != nil {
			return nil, err
		}
		tryCount++
		if o.MaxSizeLimit == 0 || len(resData) <= o.MaxSizeLimit ||
			!o.canDoQualityCompress() || o.Quality == minQuality || tryCount > 5 {
			return resData, nil
		}
		// refer from imgproxy
		delta := float64(len(resData)) / float64(o.MaxSizeLimit)
		var decreaseNum int
		switch {
		case delta > 2:
			decreaseNum = 10 * tryCount
		default:
			decreaseNum = 5 * tryCount
		}
		if decreaseNum > 30 {
			decreaseNum = 30
		}
		o.Quality = int(float64(o.Quality)) - decreaseNum
		if o.Quality < minQuality {
			o.Quality = minQuality
		}
	}
}

// readImageType determines the image format from the buffer
func readImageType(buf []byte) string {
	length := C.size_t(len(buf))
	imageBuf := unsafe.Pointer(&buf[0])
	load := C.vips_foreign_find_load_buffer(imageBuf, length)
	return C.GoString(load)
}

// isTypeSupportedLoad checks if the image type is supported for loading
func isTypeSupportedLoad(t ImageType) bool {
	if t == JPEG {
		return int(C.vips_type_find_bridge(C.JPEG)) != 0
	}
	if t == WEBP {
		return int(C.vips_type_find_bridge(C.WEBP)) != 0
	}
	if t == PNG {
		return int(C.vips_type_find_bridge(C.PNG)) != 0
	}
	if t == GIF {
		return int(C.vips_type_find_bridge(C.GIF)) != 0
	}
	if t == PDF {
		return int(C.vips_type_find_bridge(C.PDF)) != 0
	}
	if t == SVG {
		return int(C.vips_type_find_bridge(C.SVG)) != 0
	}
	if t == TIFF {
		return int(C.vips_type_find_bridge(C.TIFF)) != 0
	}
	if t == MAGICK {
		return int(C.vips_type_find_bridge(C.MAGICK)) != 0
	}
	if t == HEIF {
		return int(C.vips_type_find_bridge(C.HEIF)) != 0
	}
	if t == AVIF {
		return int(C.vips_type_find_bridge(C.HEIF)) != 0
	}
	if t == BMP {
		return int(C.vips_type_find_bridge(C.MAGICK)) != 0
	}
	return false
}

// isTypeSupportedSave checks if the image type is supported for saving
func isTypeSupportedSave(t ImageType) bool {
	if t == JPEG {
		return int(C.vips_type_find_save_bridge(C.JPEG)) != 0
	}
	if t == WEBP {
		return int(C.vips_type_find_save_bridge(C.WEBP)) != 0
	}
	if t == PNG {
		return int(C.vips_type_find_save_bridge(C.PNG)) != 0
	}
	if t == TIFF {
		return int(C.vips_type_find_save_bridge(C.TIFF)) != 0
	}
	if t == HEIF {
		return int(C.vips_type_find_save_bridge(C.HEIF)) != 0
	}
	if t == AVIF {
		return int(C.vips_type_find_save_bridge(C.HEIF)) != 0
	}
	if t == GIF {
		return int(C.vips_type_find_save_bridge(C.GIF)) != 0
	}
	if t == BMP {
		return int(C.vips_type_find_save_bridge(C.MAGICK)) != 0
	}
	return false
}

// vipsSave saves the image in the specified format with given options
func vipsSave(image *C.VipsImage, o SaveOptions) ([]byte, error) {

	length := C.size_t(0)
	saveErr := C.int(0)
	strip := C.int(boolToInt(o.StripMetadata))
	interlace := C.int(boolToInt(o.Interlace))
	quality := C.int(o.Quality)
	lossless := C.int(boolToInt(o.Lossless))
	palette := C.int(boolToInt(o.Palette))
	speed := C.int(o.Speed)
	smartSubSample := C.int(boolToInt(o.SmartSubSample))

	if o.Type != 0 && !isTypeSupportedSave(o.Type) {
		return nil, fmt.Errorf("VIPS cannot save to %#v", ImageTypes[o.Type])
	}

	breakSS := breakChromaSubSample(image, o.OriType)
	var ptr unsafe.Pointer
	switch o.Type {
	case WEBP:
		if breakSS {
			saveErr = C.vips_webpsave_bridge(image, &ptr, &length, strip, quality, lossless, C.int(1))
		} else {
			saveErr = C.vips_webpsave_bridge(image, &ptr, &length, strip, quality, lossless, smartSubSample)
		}
	case PNG:
		saveErr = C.vips_pngsave_bridge(image, &ptr, &length, strip, C.int(o.Compression), quality, interlace, palette, speed)
	case TIFF:
		saveErr = C.vips_tiffsave_bridge(image, &ptr, &length)
	case HEIF:
		saveErr = C.vips_heifsave_bridge(image, &ptr, &length, strip, quality, lossless)
	case AVIF:
		saveErr = C.vips_avifsave_bridge(image, &ptr, &length, strip, quality, lossless, speed)
	case GIF:
		saveErr = C.vips_gifsave_bridge(image, &ptr, &length, strip)
	default:
		subSample := SubSampleOn
		if breakSS {
			subSample = SubSampleOff
		}
		saveErr = C.vips_jpegsave_bridge(image, &ptr, &length, strip, quality, interlace, C.int(subSample))
	}

	if int(saveErr) != 0 {
		return nil, catchVipsError()
	}

	buf := C.GoBytes(ptr, C.int(length))

	// Clean up
	C.g_free(C.gpointer(ptr))
	C.vips_error_clear()

	return buf, nil
}

// 避免色度采样
func breakChromaSubSample(image *C.VipsImage, oriType ImageType) bool {
	if oriType == PNG {
		return true
	}
	if oriType == JPEG {
		subSample := vipsExifStringTag(image, jpegChromaSubSample)
		return subSample == "4:4:4"
	}
	return false
}

func vipsExifStringTag(image *C.VipsImage, tag string) string {
	cTag := C.CString(tag)
	defer C.free(unsafe.Pointer(cTag))
	return vipsExifShort(C.GoString(C.vips_exif_tag(image, cTag)))
}

func vipsExifShort(s string) string {
	i := strings.Index(s, " (")
	if i > 0 {
		return s[:i]
	}
	return s
}

// preSave performs preprocessing operations before saving the image
func preSave(image *C.VipsImage, o SaveOptions) (*C.VipsImage, error) {
	var err error
	if o.AutoRotate {
		image, err = vipsAutoRotate(image)
		if err != nil {
			return nil, err
		}
	}
	if o.StripMetadata {
		image, err = vipsStrip(image)
		if err != nil {
			return nil, err
		}
	}
	if o.Background.Exist {
		image, err = vipsFlattenBackground(image, o.Background)
		if err != nil {
			return nil, err
		}
	}
	if vipsHasEmbeddedIcc(image) {
		image, err = vipsTransformColourProfile(image)
	} else {
		image, err = vipsColourSpace(image, InterpretationSRGB)
	}
	if err != nil {
		return nil, err
	}
	vipsRemoveProfile(image)
	return image, nil
}

// vipsAutoRotate automatically rotates the image based on EXIF orientation
func vipsAutoRotate(image *C.VipsImage) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_autorot_bridge(image, &out)
	if err != 0 {
		return nil, catchVipsError()
	}

	return out, nil
}

func vipsFlipHorizontal(image *C.VipsImage) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_flip_horizontal_bridge(image, &out)
	if err != 0 {
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsStrip removes all metadata from the image
func vipsStrip(image *C.VipsImage) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_strip(image, &out, C.gboolean(1))
	if err != 0 {
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsFlattenBackground flattens the image background with specified color
func vipsFlattenBackground(image *C.VipsImage, background Color) (*C.VipsImage, error) {
	var outImage *C.VipsImage

	backgroundC := [3]C.double{
		C.double(background.R),
		C.double(background.G),
		C.double(background.B),
	}

	if vipsHasAlpha(image) {
		err := C.vips_flatten_background_brigde(image, &outImage,
			backgroundC[0], backgroundC[1], backgroundC[2])
		if int(err) != 0 {
			return nil, catchVipsError()
		}
		C.g_object_unref(C.gpointer(image))
		image = outImage
	}

	return image, nil
}

// vipsHasEmbeddedIcc checks if the image has an embedded ICC profile
func vipsHasEmbeddedIcc(image *C.VipsImage) bool {
	return int(C.vips_has_embedded_icc(image)) > 0
}

// vipsTransformColourProfile transforms the image color profile
func vipsTransformColourProfile(image *C.VipsImage) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_icc_transform_bridge(image, &out)
	if err != 0 {
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsColourSpace converts the image to the specified color space
func vipsColourSpace(input *C.VipsImage, interpretation Interpretation) (*C.VipsImage, error) {
	var image *C.VipsImage
	// Apply the proper colour space
	if vipsColourspaceIsSupported(input) {
		defer C.g_object_unref(C.gpointer(input))
		err := C.vips_colourspace_bridge(input, &image, C.VipsInterpretation(interpretation))
		if int(err) != 0 {
			return nil, catchVipsError()
		}
		return image, nil
	}
	return input, nil
}

// vipsColourspaceIsSupported checks if the color space conversion is supported
func vipsColourspaceIsSupported(image *C.VipsImage) bool {
	return int(C.vips_colourspace_issupported_bridge(image)) == 1
}

// vipsRemoveProfile removes the ICC profile from the image
func vipsRemoveProfile(image *C.VipsImage) {
	C.remove_profile(image)
}

// vipsHasAlpha checks if the image has an alpha channel
func vipsHasAlpha(image *C.VipsImage) bool {
	return int(C.has_alpha_channel(image)) > 0
}

// catchVipsError captures and returns the last VIPS error
func catchVipsError() error {
	s := C.GoString(C.vips_error_buffer())
	C.vips_error_clear()
	C.vips_thread_shutdown()
	return errors.New(s)
}

// vipsRotate rotates the image by the specified angle
func vipsRotate(image *C.VipsImage, angle Angle) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_rotate_bridge(image, &out, C.int(angle))
	if err != 0 {
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsCircle applies a circular mask to the image
func vipsCircle(image *C.VipsImage, radius int) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_circle(image, &out, C.int(radius))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsRoundedRect applies a rounded rectangle mask to the image
func vipsRoundedRect(image *C.VipsImage, radius int) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_rounded_rect(image, &out, C.int(radius))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsResize resizes the image to the specified dimensions, but keep original aspect ratio
func vipsResize(image *C.VipsImage, width, height int) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_resize_bridge(image, &out, C.int(width), C.int(height))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsResize resizes the image to the specified dimensions
func vipsResizeForce(image *C.VipsImage, width, height int) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_resize_force_bridge(image, &out, C.int(width), C.int(height))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsSmartCrop performs intelligent cropping of the image
func vipsSmartCrop(image *C.VipsImage, width, height int) (*C.VipsImage, error) {
	var buf *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_smartcrop_bridge(image, &buf, C.int(width), C.int(height))
	if err != 0 {
		return nil, catchVipsError()
	}
	return buf, nil
}

// vipsCrop crops the image to the specified dimensions
func vipsCrop(image *C.VipsImage, left, top, width, height int) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.mms_vips_crop(image, &out, C.int(left), C.int(top), C.int(width), C.int(height))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsBlur applies Gaussian blur to the image with optional approximation for large images
func vipsBlur(image *C.VipsImage, sigma int, approximate bool) (*C.VipsImage, error) {
	var err error
	// Check if approximate blur is needed for large images
	needApproximateBlur := approximate && (image.Xsize > blurApproximateSize || image.Ysize > blurApproximateSize)
	oriWidth, oriHeight := int(image.Xsize), int(image.Ysize)
	if needApproximateBlur {
		// Shrink image for faster blur processing
		image, err = vipsResize(image, blurApproximateSize, blurApproximateSize)
		if err != nil {
			return nil, err
		}
	}
	// Apply blur effect
	image, err = vipsGaussianBlur(image, float64(sigma))
	if err != nil {
		return nil, err
	}
	if needApproximateBlur {
		// Resize back to original dimensions
		image, err = vipsResize(image, oriWidth, oriHeight)
		if err != nil {
			return nil, err
		}
	}
	return image, nil
}

// vipsGaussianBlur applies Gaussian blur with specified sigma value
func vipsGaussianBlur(image *C.VipsImage, sigma float64) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_gaussblur_bridge(image, &out, C.double(sigma))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsWatermark adds text watermark to the image
func vipsWatermark(image *C.VipsImage, w TextWatermarkConfig) (*C.VipsImage, error) {
	var out *C.VipsImage

	// Defaults
	noReplicate := 0
	if w.NoReplicate {
		noReplicate = 1
	}
	horizontalCenter := 0
	if w.HorizontalCenter {
		horizontalCenter = 1
	}
	verticalCenter := 0
	if w.VerticalCenter {
		verticalCenter = 1
	}
	relativePosition := 0
	if w.RelativePosition {
		relativePosition = 1
	}

	align := C.VipsAlign(w.TextAlign)

	text := C.CString(w.Text)
	font := C.CString(w.Font)
	background := [3]C.double{C.double(w.Background.R), C.double(w.Background.G), C.double(w.Background.B)}

	textOpts := vipsWatermarkTextOptions{text, font}
	opts := vipsWatermarkOptions{C.int(w.Left), C.int(w.Top), C.int(w.Width), C.int(w.DPI), C.int(w.MarginLeft), C.int(w.MarginTop), C.int(w.XCount), C.int(w.YCount), C.int(w.XTextRatio), C.int(noReplicate), C.float(w.Opacity), C.float(w.Rotation), C.int(horizontalCenter), C.int(verticalCenter), align, background, C.int(relativePosition)}

	defer C.free(unsafe.Pointer(text))
	defer C.free(unsafe.Pointer(font))

	err := C.vips_watermark(image, &out, (*C.WatermarkTextOptions)(unsafe.Pointer(&textOpts)), (*C.WatermarkOptions)(unsafe.Pointer(&opts)))
	if err != 0 {
		if err == 1001 {
			return nil, utils.ErrInvalidParam
		}
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsGravity adjusts image dimensions while maintaining aspect ratio
func vipsGravity(image *C.VipsImage, width, height int, bg Color) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))
	err := C.vips_gravity_bridge(image, &out, C.int(width), C.int(height), C.double(bg.R), C.double(bg.G), C.double(bg.B))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsDrawWatermark adds image watermark to the image
func vipsDrawWatermark(image *C.VipsImage, o WatermarkImageConfig) (*C.VipsImage, error) {
	var out *C.VipsImage

	watermark, _, e := vipsRead(o.Buf)
	if e != nil {
		return nil, e
	}

	horizontalCenter := 0
	if o.HorizontalCenter {
		horizontalCenter = 1
	}
	verticalCenter := 0
	if o.VerticalCenter {
		verticalCenter = 1
	}
	relativePosition := 0
	if o.RelativePosition {
		relativePosition = 1
	}

	opts := vipsWatermarkImageOptions{C.int(o.Left), C.int(o.Top), C.float(o.Opacity), C.int(horizontalCenter), C.int(verticalCenter), C.int(o.XRatio), C.int(o.YRatio), C.int(relativePosition)}

	err := C.vips_watermark_image(image, watermark, &out, (*C.WatermarkImageOptions)(unsafe.Pointer(&opts)))

	if err != 0 {
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsHybridWatermark adds both text and image watermark to the image
func vipsHybridWatermark(image *C.VipsImage, o HybridWatermarkConfig) (*C.VipsImage, error) {
	var out *C.VipsImage

	watermark, _, e := vipsRead(o.Buf)
	if e != nil {
		return nil, e
	}
	text := C.CString(getPangoText(o.TextColor, o.Text))
	font := C.CString(o.Font)
	align := C.VipsAlign(o.TextAlign)
	horizontalCenter := 0
	if o.HorizontalCenter {
		horizontalCenter = 1
	}
	verticalCenter := 0
	if o.VerticalCenter {
		verticalCenter = 1
	}
	relativePosition := 0
	if o.RelativePosition {
		relativePosition = 1
	}
	if o.PositionType == 0 {
		o.PositionType = TextRightImgLeft
	}
	if o.HybridAlign == 0 {
		o.HybridAlign = AlignCenter
	}
	if o.Opacity <= 0 || o.Opacity > 1 {
		o.Opacity = 1
	}

	opts := vipsHybridWatermarkOptions{text, font, align, C.int(o.DPI), C.float(o.Opacity),
		C.int(o.Left), C.int(o.Top), C.int(horizontalCenter), C.int(verticalCenter), C.int(o.PositionType), C.int(o.Gap), C.int(o.XRatio), C.VipsAlign(o.HybridAlign), C.int(relativePosition)}

	err := C.vips_hybrid_image(image, watermark, &out, (*C.HybridWatermarkOptions)(unsafe.Pointer(&opts)))
	defer C.free(unsafe.Pointer(text))
	defer C.free(unsafe.Pointer(font))
	if err != 0 {
		if err == 1001 {
			return nil, utils.ErrInvalidParam
		}
		return nil, catchVipsError()
	}

	return out, nil
}

// vipsBrightness adjusts the brightness of the image
func vipsBrightness(image *C.VipsImage, brightness float64) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_brightness_bridge(image, &out, C.double(brightness))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// vipsContrast adjusts the contrast of the image
func vipsContrast(image *C.VipsImage, contrast float64) (*C.VipsImage, error) {
	var out *C.VipsImage
	defer C.g_object_unref(C.gpointer(image))

	err := C.vips_contrast_bridge(image, &out, C.double(contrast))
	if err != 0 {
		return nil, catchVipsError()
	}
	return out, nil
}

// clearImage frees the memory allocated for the VipsImage
func clearImage(image *C.VipsImage) {
	if image != nil {
		C.clear_image(&image)
	}
}
