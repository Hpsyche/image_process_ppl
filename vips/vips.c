/**
 * vips.c
 * Implementation of libvips image processing library interface
 */

#include "vips.h"

/**
 * global variables
 */
#define VIPS_META_PALETTE_BITS_DEPTH "palette-bit-depth"

const char *circleFmt = "<svg viewBox=\"0 0 %d %d\"> <circle cx=\"%d\" cy=\"%d\" r=\"%d\" fill=\"#000\"/></svg>";
const char *roundedRectFmt = "<svg viewBox=\"0 0 %1$d %2$d\"> <rect rx=\"%3$d\" ry=\"%3$d\" x=\"0\" y=\"0\" width=\"%1$d\" height=\"%2$d\" fill=\"#000\"/></svg>";
VipsArrayDouble *whiteBackground = NULL;


// ==================== Initialization Functions ====================
/**
 * Initialize global variables
 */
void vips_var_init()
{
	whiteBackground = vips_array_double_newv(1, 255.0);
}

#if (VIPS_MAJOR_VERSION == 7 && VIPS_MINOR_VERSION < 41)
#undef vips_init
int vips_init(const char *argv0)
{
	return VIPS_INIT(argv0);
}
#endif

int vips_is_16bit(VipsInterpretation interpretation)
{
	return interpretation == VIPS_INTERPRETATION_RGB16 || interpretation == VIPS_INTERPRETATION_GREY16;
}

/**
 * Check if image has alpha channel
 */
int
has_alpha_channel(VipsImage *image)
{
	return (
						 (image->Bands == 2 && image->Type == VIPS_INTERPRETATION_B_W) ||
						 (image->Bands == 4 && image->Type != VIPS_INTERPRETATION_CMYK) ||
						 (image->Bands == 5 && image->Type == VIPS_INTERPRETATION_CMYK))
						 ? 1
						 : 0;
}

// ==================== Read Functions ====================
/**
 * Find vips operation for image type
 */
int vips_type_find_bridge(int t)
{
	if (t == GIF)
	{
		return vips_type_find("VipsOperation", "gifload");
	}
	if (t == PDF)
	{
		return vips_type_find("VipsOperation", "pdfload");
	}
	if (t == TIFF)
	{
		return vips_type_find("VipsOperation", "tiffload");
	}
	if (t == SVG)
	{
		return vips_type_find("VipsOperation", "svgload");
	}
	if (t == WEBP)
	{
		return vips_type_find("VipsOperation", "webpload");
	}
	if (t == PNG)
	{
		return vips_type_find("VipsOperation", "pngload");
	}
	if (t == JPEG)
	{
		return vips_type_find("VipsOperation", "jpegload");
	}
	if (t == MAGICK)
	{
		return vips_type_find("VipsOperation", "magickload");
	}
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 8))
	if (t == HEIF)
	{
		return vips_type_find("VipsOperation", "heifload");
	}
#endif
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 12))
	if (t == GIF)
	{
		return vips_type_find("VipsOperation", "gifsave_buffer");
	}
#endif
	return 0;
}

/**
 * Initialize image from buffer
 */
int vips_init_image(void *buf, size_t len, int imageType, VipsImage **out, int getAnimationFirstFrame)
{
	int code = 1;

	if (imageType == JPEG)
	{
		code = vips_jpegload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
	}
	else if (imageType == PNG)
	{
		code = vips_pngload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
	}
	else if (imageType == WEBP)
	{
		code = vips_webpload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
	}
	else if (imageType == BMP)
	{
		code = vips_magickload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
	}
	else if (imageType == TIFF)
	{
		code = vips_tiffload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
#if (VIPS_MAJOR_VERSION >= 8)
#if (VIPS_MINOR_VERSION >= 3)
	}
	else if (imageType == GIF)
	{
		if (getAnimationFirstFrame > 0)
		{
			code = vips_gifload_buffer(buf, len, out, "access", VIPS_ACCESS_SEQUENTIAL, NULL);
		}
		else
		{
			code = vips_gifload_buffer(buf, len, out, "n", -1, "access", VIPS_ACCESS_SEQUENTIAL, NULL);
		}
	}
	else if (imageType == PDF)
	{
		code = vips_pdfload_buffer(buf, len, out, "n", -1, NULL);
	}
	else if (imageType == SVG)
	{
		code = vips_svgload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
#endif
	}
	else if (imageType == MAGICK)
	{
		code = vips_magickload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
#endif
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 8))
	}
	else if (imageType == HEIF)
	{
		code = vips_heifload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
#endif
#if (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 9)
	}
	else if (imageType == AVIF)
	{
		code = vips_heifload_buffer(buf, len, out, "access", VIPS_ACCESS_RANDOM, NULL);
#endif
	}

	return code;
}

// ==================== Save Functions ====================
/**
 * Find vips operation for image type
 */
int vips_type_find_save_bridge(int t)
{
	if (t == TIFF)
	{
		return vips_type_find("VipsOperation", "tiffsave_buffer");
	}
	if (t == WEBP)
	{
		return vips_type_find("VipsOperation", "webpsave_buffer");
	}
	if (t == PNG)
	{
		return vips_type_find("VipsOperation", "pngsave_buffer");
	}
	if (t == JPEG)
	{
		return vips_type_find("VipsOperation", "jpegsave_buffer");
	}
	if (t == MAGICK)
	{
		return vips_type_find("VipsOperation", "magicksave_buffer");
	}
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 8))
	if (t == HEIF)
	{
		return vips_type_find("VipsOperation", "heifsave_buffer");
	}
#endif
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 12))
	if (t == GIF)
	{
		return vips_type_find("VipsOperation", "gifsave_buffer");
	}
#endif
	return 0;
}

/**
 * Save image to buffer
 */
int vips_jpegsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int interlace, int sub_sample)
{
		return vips_jpegsave_buffer(in, buf, len,
																"strip", INT_TO_GBOOLEAN(strip),
																"Q", quality,
																"optimize_coding", TRUE,
																"interlace", INT_TO_GBOOLEAN(interlace),
																"background", whiteBackground,
																"subsample_mode", sub_sample,
																NULL);
}

/**
 * Save image to buffer
 */
int vips_pngsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int compression, int quality, int interlace, int palette, int speed)
{
#if (VIPS_MAJOR_VERSION >= 8 && VIPS_MINOR_VERSION >= 7)
	int effort = 10 - speed;
	return vips_pngsave_buffer(in, buf, len,
														 "strip", INT_TO_GBOOLEAN(strip),
														 "compression", compression,
														 "interlace", INT_TO_GBOOLEAN(interlace),
														 "filter", VIPS_FOREIGN_PNG_FILTER_ALL,
														 "palette", INT_TO_GBOOLEAN(palette),
														 "Q", quality,
														 "effort", effort,
														 NULL);
#else
	return vips_pngsave_buffer(in, buf, len,
														 "strip", INT_TO_GBOOLEAN(strip),
														 "compression", compression,
														 "interlace", INT_TO_GBOOLEAN(interlace),
														 NULL);
#endif
}

/**
 * Save image to buffer
 */
int vips_webpsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int lossless, int smartSubSample)
{
	return vips_webpsave_buffer(in, buf, len,
															"strip", INT_TO_GBOOLEAN(strip),
															"Q", quality,
															"near_lossless", INT_TO_GBOOLEAN(lossless),
															"smart_subsample", INT_TO_GBOOLEAN(smartSubSample),
															NULL);
}

/**
 * Save image to buffer
 */
int vips_tiffsave_bridge(VipsImage *in, void **buf, size_t *len)
{
#if (VIPS_MAJOR_VERSION >= 8 && VIPS_MINOR_VERSION >= 5)
	return vips_tiffsave_buffer(in, buf, len, NULL);
#else
	return 0;
#endif
}

/**
 * Save image to buffer
 */
int vips_avifsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int lossless, int speed)
{
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION >= 8 && VIPS_MINOR_VERSION > 10) || (VIPS_MAJOR_VERSION >= 8 && VIPS_MINOR_VERSION >= 10 && VIPS_MICRO_VERSION >= 2))
	return vips_heifsave_buffer(in, buf, len,
															"strip", INT_TO_GBOOLEAN(strip),
															"Q", quality,
															"lossless", INT_TO_GBOOLEAN(lossless),
															"compression", VIPS_FOREIGN_HEIF_COMPRESSION_AV1,
															"speed", speed,
															NULL);
#elif (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 9))
	return vips_heifsave_buffer(in, buf, len,
															"strip", INT_TO_GBOOLEAN(strip),
															"Q", quality,
															"lossless", INT_TO_GBOOLEAN(lossless),
															"compression", VIPS_FOREIGN_HEIF_COMPRESSION_AV1,
															NULL);
#else
	return 0;
#endif
}

/**
 * Save image to buffer
 */
int vips_heifsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int lossless)
{
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 8))
	return vips_heifsave_buffer(in, buf, len,
															"strip", INT_TO_GBOOLEAN(strip),
															"Q", quality,
															"lossless", INT_TO_GBOOLEAN(lossless),
															"subsample_mode", VIPS_FOREIGN_SUBSAMPLE_ON,
															"speed", 8,
															NULL);
#else
	return 0;
#endif
}

/**
 * Save image to buffer
 */
int vips_gifsave_bridge(VipsImage *in, void **buf, size_t *len, int strip)
{
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION == 8 && VIPS_MINOR_VERSION >= 12))
	return vips_gifsave_buffer(in, buf, len,
														 "strip", INT_TO_GBOOLEAN(strip),
														 NULL);
#else
	return 0;
#endif
}


// ==================== ICC/EXIF Functions ====================
/**
 * Check if image has embedded profile
 */
unsigned long
has_profile_embed(VipsImage *image)
{
	return vips_image_get_typeof(image, VIPS_META_ICC_NAME);
}

/**
 * Remove image profile and related metadata
 */
void
remove_profile(VipsImage *image)
{
    vips_image_remove(image, VIPS_META_ICC_NAME);
    vips_image_remove(image, IMGPROXY_META_ICC_NAME);
    vips_image_remove(image, "exif-ifd0-WhitePoint");
    vips_image_remove(image, "exif-ifd0-PrimaryChromaticities");
    vips_image_remove(image, "exif-ifd2-ColorSpace");
}

/**
 * Get ICC profile header
 */
static const void *
vips_icc_get_header(VipsImage *in)
{
  const void *data = NULL;
  size_t data_len = 0;

  if (!vips_image_get_typeof(in, VIPS_META_ICC_NAME) ||
      vips_image_get_blob(in, VIPS_META_ICC_NAME, &data, &data_len))
    return NULL;

  /* Less than header size
   */
  if (!data || data_len < 128)
    return NULL;

  return data;
}

/**
 * Get ICC profile color space
 */
VipsPCS
vips_icc_get_pcs(VipsImage *in)
{
  const void *data = vips_icc_get_header(in);
  if (!data)
    return VIPS_PCS_LAB;

  if (memcmp(data + 20, "XYZ ", 4) == 0)
    return VIPS_PCS_XYZ;

  return VIPS_PCS_LAB;
}

/**
 * Transform image to sRGB
 */
int vips_icc_transform_bridge(VipsImage *in, VipsImage **out)
{
	return vips_icc_transform(in, out, "sRGB", "embedded", TRUE, "pcs", vips_icc_get_pcs(in), NULL);
}

/**
 * Check if image has embedded ICC profile
 */
int
vips_has_embedded_icc(VipsImage *in)
{
  return vips_image_get_typeof(in, VIPS_META_ICC_NAME) != 0;
}

/**
 * Strip image metadata
 */
int
vips_strip(VipsImage *in, VipsImage **out, int keep_exif_copyright)
{
  static double default_resolution = 72.0 / 25.4;

  VipsStripOptions opts = {
    .strip_all = 0,
    .keep_exif_copyright = FALSE,
    .keep_animation = TRUE,
  };

  if (vips_copy(
          in, out,
          "xres", default_resolution,
          "yres", default_resolution,
          NULL))
    return 1;

  vips_image_map(*out, vips_strip_fn, &opts);

  return 0;
}

/**
 * Strip image metadata
 */
void *
vips_strip_fn(VipsImage *in, const char *name, GValue *value, void *a)
{
	VipsStripOptions *opts = (VipsStripOptions *)a;

	if (strcmp(name, "vips-sequential") == 0)
		return NULL;

	if (!opts->strip_all)
	{
		if ((strcmp(name, VIPS_META_ICC_NAME) == 0) ||
				(strcmp(name, VIPS_META_PALETTE_BITS_DEPTH) == 0) ||
				(strcmp(name, "background") == 0) ||
				(strcmp(name, "vips-loader") == 0) ||
				(vips_isprefix("imgproxy-", name)))
			return NULL;

		if (opts->keep_exif_copyright)
			if ((strcmp(name, VIPS_META_EXIF_NAME) == 0) ||
					(strcmp(name, "exif-ifd0-Copyright") == 0) ||
					(strcmp(name, "exif-ifd0-Artist") == 0))
				return NULL;

		if (opts->keep_animation)
			if ((strcmp(name, "page-height") == 0) ||
					(strcmp(name, "delay") == 0) ||
					(strcmp(name, "loop") == 0) ||
					(strcmp(name, "n-pages") == 0))
				return NULL;
	}

	vips_image_remove(in, name);

	return NULL;
}

/**
 * Get EXIF tag
 */
const char *
vips_exif_tag(VipsImage *image, const char *tag)
{
	const char *exif;
	if (
			vips_image_get_typeof(image, tag) != 0 &&
			!vips_image_get_string(image, tag, &exif))
	{
		return &exif[0];
	}
	return "";
}

/**
 * Check if color space is supported
 */
int vips_colourspace_issupported_bridge(VipsImage *in)
{
	return vips_colourspace_issupported(in) ? 1 : 0;
}

/**
 * Convert color space
 */
int vips_colourspace_bridge(VipsImage *in, VipsImage **out, VipsInterpretation space)
{
	return vips_colourspace(in, out, space, NULL);
}

// ==================== Basic Process Functions ====================
/**
 * Resize image
 */
int vips_resize_force_bridge(VipsImage *image, VipsImage **out, int width, int height)
{
	return vips_thumbnail_image(image, out, width, "height", height, "size", VIPS_SIZE_FORCE, NULL);
}

/**
 * Resize image with keep aspect ratio
 */
int vips_resize_bridge(VipsImage *image, VipsImage **out, int width, int height)
{
	return vips_thumbnail_image(image, out, width, "height", height, NULL);
}

/**
 * Crop image
 */
int mms_vips_crop(VipsImage *image, VipsImage **out, int left, int top, int width, int height)
{
	return vips_crop(image, out, left, top, width, height, NULL);
}

/**
 * Create rounded rectangle
 */
int vips_rounded_rect(VipsImage *image, VipsImage **out, int radius)
{
	char *svg;
	svg = g_strdup_printf(
			roundedRectFmt, image->Xsize, image->Ysize, radius);
	if (get_and_join_image_from_SVG(image, out, svg))
	{
		g_free(svg);
		return 1;
	}
	g_free(svg);

	return 0;
}

/**
 * Create circle
 */
int vips_circle(VipsImage *image, VipsImage **out, int radius)
{
	int tmpX = image->Xsize / 2;
	int tmpY = image->Ysize / 2;
	int targetRadius = min(tmpX, tmpY);
	if (radius < targetRadius)
	{
		targetRadius = radius;
	}
	char *svg;
	svg = g_strdup_printf(
			circleFmt, image->Xsize, image->Ysize, tmpX, tmpY, targetRadius);
	if (get_and_join_image_from_SVG(image, out, svg))
	{
		g_free(svg);
		return 1;
	}
	g_free(svg);
	// Crop center image.
	VipsImage *alpha = *out;
	if (vips_crop(alpha, out, tmpX - targetRadius, tmpY - targetRadius, targetRadius * 2, targetRadius * 2, NULL))
	{
		g_object_unref(alpha);
		return 1;
	}
	g_object_unref(alpha);

	return 0;
}

/**
 * Get and join image from SVG
 */
int get_and_join_image_from_SVG(VipsImage *image, VipsImage **out, char *svg)
{
	// new image
	VipsImage *alpha;
	if (!(alpha = vips_image_new_from_buffer(svg, strlen(svg), "", NULL)))
	{
		return 1;
	}

	// Get the alpha from the SVG image.
	if (vips_extract_band(alpha, out, 3, NULL))
	{
		g_object_unref(alpha);
		return 1;
	}
	g_object_unref(alpha);

	/* Join to the main image.
	 */
	alpha = *out;
	if (vips_bandjoin2(image, alpha, out, NULL))
	{
		g_object_unref(alpha);
		return 1;
	}
	g_object_unref(alpha);

	return 0;
}

/**
 * Smart crop image
 */
int vips_smartcrop_bridge(VipsImage *in, VipsImage **out, int width, int height)
{
#if (VIPS_MAJOR_VERSION >= 8 && VIPS_MINOR_VERSION >= 5)
	return vips_smartcrop(in, out, width, height, NULL);
#else
	return 0;
#endif
}

/**
 * Auto rotate image
 */
int vips_flip_horizontal_bridge(VipsImage *in, VipsImage **out)
{
	return vips_flip(in, out, VIPS_DIRECTION_HORIZONTAL, NULL);
}

/**
 * Auto rotate image
 */
int vips_autorot_bridge(VipsImage *in, VipsImage **out)
{
	return vips_autorot(in, out, NULL);
}

/**
 * Rotate image
 */
int vips_rotate_bridge(VipsImage *in, VipsImage **out, int angle)
{
	int rotate = VIPS_ANGLE_D0;

	angle %= 360;

	if (angle == 45)
	{
		rotate = VIPS_ANGLE45_D45;
	}
	else if (angle == 90)
	{
		rotate = VIPS_ANGLE_D90;
	}
	else if (angle == 135)
	{
		rotate = VIPS_ANGLE45_D135;
	}
	else if (angle == 180)
	{
		rotate = VIPS_ANGLE_D180;
	}
	else if (angle == 225)
	{
		rotate = VIPS_ANGLE45_D225;
	}
	else if (angle == 270)
	{
		rotate = VIPS_ANGLE_D270;
	}
	else if (angle == 315)
	{
		rotate = VIPS_ANGLE45_D315;
	}
	else
	{
		angle = 0;
	}

	if (angle > 0 && angle % 90 != 0)
	{
		return vips_rot45(in, out, "angle", rotate, NULL);
	}
	else
	{
		return vips_rot(in, out, rotate, NULL);
	}
}

/**
 * Gravity image
 */
int vips_gravity_bridge(VipsImage *in, VipsImage **out, int width, int height, double r, double g, double b)
{
    int result;
    if (has_alpha_channel(in) == 1)
    {
        double background[4] = {r, g, b, 0.0};
        VipsArrayDouble *vipsBackground = vips_array_double_new(background, 4);
        result = vips_gravity(in, out, VIPS_COMPASS_DIRECTION_CENTRE, width, height, "background", vipsBackground, NULL);
        vips_area_unref(VIPS_AREA(vipsBackground));
    }
    else
    {
        double background[3] = {r, g, b};
        VipsArrayDouble *vipsBackground = vips_array_double_new(background, 3);
        result = vips_gravity(in, out, VIPS_COMPASS_DIRECTION_CENTRE, width, height, "background", vipsBackground, NULL);
        vips_area_unref(VIPS_AREA(vipsBackground));
    }
    return result;
}

// ==================== Filter Process Functions ====================
/**
 * Brightness image
 */
int vips_brightness_bridge(VipsImage *in, VipsImage **out, double k)
{
	return vips_linear1(in, out, 1.0, k, NULL);
}

/**
 * Contrast image
 */
int vips_contrast_bridge(VipsImage *in, VipsImage **out, double k)
{
	return vips_linear1(in, out, k, 0.0, NULL);
}

/**
 * Gaussian blur image
 */
int vips_gaussblur_bridge(VipsImage *in, VipsImage **out, double sigma)
{
#if (VIPS_MAJOR_VERSION == 7 && VIPS_MINOR_VERSION < 41)
	return vips_gaussblur(in, out, (int)sigma, NULL);
#else
	return vips_gaussblur(in, out, sigma, "precision", VIPS_PRECISION_APPROXIMATE, NULL);
#endif
}

// ==================== Watermark Process Functions ====================
/**
 * Fix watermark x-coordinate for embedding
 */
int watermark_x_fix(VipsImage *ori, VipsImage *sub, int left, int relative)
{
    int x;
    if (left >= 0)
    {
        if (relative)
        {
            x = ori->Xsize * left / 100;
        }
        else
        {
            x = left;
        }
    }
    else
    {
        if (relative)
        {
            x = ori->Xsize - sub->Xsize + ori->Xsize * left / 100;
        }
        else
        {
            x = ori->Xsize - sub->Xsize + left;
        }
    }
    if (x > (ori->Xsize - sub->Xsize))
    {
        x = ori->Xsize - sub->Xsize;
    }
    if (x < 0)
    {
        x = 0;
    }
    return x;
}

/**
 * Fix watermark y-coordinate for embedding
 */
int watermark_y_fix(VipsImage *ori, VipsImage *sub, int top, int relative)
{
    int y;
    if (top >= 0)
    {
        if (relative)
        {
            y = ori->Ysize * top / 100;
        }
        else
        {
            y = top;
        }
    }
    else
    {
        if (relative)
        {
            y = ori->Ysize - sub->Ysize + ori->Ysize * top / 100;
        }
        else
        {
            y = ori->Ysize - sub->Ysize + top;
        }
    }
    if (y > (ori->Ysize - sub->Ysize))
    {
        y = ori->Ysize - sub->Ysize;
    }
    if (y < 0)
    {
        y = 0;
    }
    return y;
}

/**
 * Embed image
 */
int vips_embed_bridge(VipsImage *in, VipsImage **out, int left, int top, int width, int height, int extend, double r, double g, double b)
{
	if (extend == VIPS_EXTEND_BACKGROUND)
	{
		if (has_alpha_channel(in) == 1)
		{
			int result;
			double background[4] = {r, g, b, 0.0};
			VipsArrayDouble *vipsBackground = vips_array_double_new(background, 4);
			result = vips_embed(in, out, left, top, width, height, "extend", extend, "background", vipsBackground, NULL);
			vips_area_unref(VIPS_AREA(vipsBackground));
			return result;
		}
		else
		{
			int result;
			double background[3] = {r, g, b};
			VipsArrayDouble *vipsBackground = vips_array_double_new(background, 3);
			result = vips_embed(in, out, left, top, width, height, "extend", extend, "background", vipsBackground, NULL);
			vips_area_unref(VIPS_AREA(vipsBackground));
			return result;
		}
	}
	return vips_embed(in, out, left, top, width, height, "extend", extend, NULL);
}

/**
 * Flatten background
 */
int vips_flatten_background_brigde(VipsImage *in, VipsImage **out, double r, double g, double b)
{
	if (vips_is_16bit(in->Type))
	{
		r = 65535 * r / 255;
		g = 65535 * g / 255;
		b = 65535 * b / 255;
	}

	double background[3] = {r, g, b};
	VipsArrayDouble *vipsBackground = vips_array_double_new(background, 3);

	return vips_flatten(in, out,
											"background", vipsBackground,
											"max_alpha", vips_is_16bit(in->Type) ? 65535.0 : 255.0,
											NULL);
}

/**
 * Replicate watermark
 */
int vips_watermark_replicate(VipsImage *orig, VipsImage *in, VipsImage **out)
{
	VipsImage *cache = NULL;

	if (
			vips_replicate(in, &cache,
										 1 + orig->Xsize / in->Xsize,
										 1 + orig->Ysize / in->Ysize, NULL) ||
			vips_crop(cache, out, 0, 0, orig->Xsize, orig->Ysize, NULL))
	{
		if (cache != NULL)
		{
			g_object_unref(cache);
		}
		return 1;
	}

	g_object_unref(cache);
	return 0;
}

/**
 * Watermark text
 */
int vips_watermark(VipsImage *in, VipsImage **out, WatermarkTextOptions *to, WatermarkOptions *o)
{
	double ones[3] = {1, 1, 1};

	VipsImage *base = vips_image_new();
	VipsImage **t = (VipsImage **)vips_object_local_array(VIPS_OBJECT(base), 13);
	t[12] = in;
	// Auto rotate image
	if (vips_autorot(t[12], &t[0], NULL))
	{
		g_object_unref(base);
		return 1;
	}

	// Generate text watermark
	if (
			vips_text(&t[1], to->Text,
								"width", o->Width,
								"dpi", o->DPI,
								"font", to->Font,
								"align", o->TextAlign,
								NULL) ||
			vips_rotate(t[1], &t[10], o->Rotation, NULL) ||
			vips_linear1(t[10], &t[2], o->Opacity, 0.0, NULL) ||
			vips_cast(t[2], &t[3], VIPS_FORMAT_UCHAR, NULL))
	{
		g_object_unref(base);
		return 1;
	}

	// Limit maximum text replication to get watermark background dimensions
	if (o->NoReplicate != 1)
	{
		if (o->XCount > 0)
		{
			// Text ratio within horizontal block (percentage, 1-100)
			if (o->XTextRatio > 0 && o->XTextRatio <= 100)
			{
				VipsImage *tmp = NULL;
				if (vips_thumbnail_image(t[3], &tmp, t[0]->Xsize / o->XCount * o->XTextRatio / 100, NULL))
				{
					if (tmp != NULL)
					{
						g_object_unref(tmp);
					}
					g_object_unref(base);
					return 1;
				}
				g_object_unref(t[3]);
				t[3] = tmp;
			}
			int marginLeft = t[0]->Xsize / o->XCount - t[3]->Xsize;
			if (marginLeft > 0)
			{
				o->MarginLeft = marginLeft / 2;
				o->Left = marginLeft / 2;
			}
		}
		if (o->YCount > 0)
		{
			int marginTop = t[0]->Ysize / o->YCount - t[3]->Ysize;
			if (marginTop > 0)
			{
				o->MarginTop = marginTop / 2;
				o->Top = marginTop / 2;
			}
		}
	}

	// Calculate watermark position in background image
	int x = o->Left, y = o->Top;
	x = watermark_x_fix(t[0], t[1], o->Left, o->RelativePosition);
	y = watermark_y_fix(t[0], t[1], o->Top, o->RelativePosition);
	int width = t[3]->Xsize + o->MarginLeft + x, height = t[3]->Ysize + o->MarginTop + y;

	// Adjust for horizontal/vertical centering
	if (o->HorizontalCenter)
	{
		x = (t[0]->Xsize - t[3]->Xsize) / 2;
		width = x + o->MarginLeft + t[3]->Xsize;
	}
	if (o->VerticalCenter)
	{
		y = (t[0]->Ysize - t[3]->Ysize) / 2;
		height = y + o->MarginTop + t[3]->Ysize;
	}

	// Scale watermark if it exceeds original image dimensions
	if (t[3]->Xsize > t[0]->Xsize || t[3]->Ysize > t[0]->Ysize)
	{
		VipsImage *tmp = NULL;
		if (vips_thumbnail_image(t[3], &tmp, t[0]->Xsize, "height", t[0]->Ysize, NULL))
		{
			if (tmp != NULL)
			{
				g_object_unref(tmp);
			}
			g_object_unref(base);
			return 1;
		}
		g_object_unref(t[3]);
		t[3] = tmp;
		x = 0;
		y = 0;
		width = t[3]->Xsize;
		height = t[3]->Ysize;
	}

	// Embed watermark
	if (t[3]->Xsize + x > t[0]->Xsize || t[3]->Ysize + y > t[0]->Ysize || vips_embed(t[3], &t[4], x, y, width, height, NULL))
	{
		g_object_unref(base);
		return 1001;
	}

	// Replicate watermark if needed
	if (o->NoReplicate != 1)
	{
		VipsImage *cache = NULL;
		if (vips_watermark_replicate(t[0], t[4], &cache))
		{
			if (cache != NULL)
			{
				g_object_unref(cache);
			}
			g_object_unref(base);
			return 1;
		}
		g_object_unref(t[4]);
		t[4] = cache;
	}

	// Add text opacity
	if (in->Bands == 4)
	{
		double fourBandBg[4] = {o->Background[0], o->Background[1], o->Background[2], 255.0};
		if (vips_black(&t[5], 1, 1, NULL) ||
				vips_linear(t[5], &t[6], ones, fourBandBg, 4, NULL))
		{
			g_object_unref(base);
			return 1;
		}
	}
	else
	{
		if (vips_black(&t[5], 1, 1, NULL) ||
				vips_linear(t[5], &t[6], ones, o->Background, 3, NULL))
		{
			g_object_unref(base);
			return 1;
		}
	}

	// Create background for text
	if (
			vips_cast(t[6], &t[7], VIPS_FORMAT_UCHAR, NULL) ||
			vips_copy(t[7], &t[8], "interpretation", t[0]->Type, NULL) ||
			vips_embed(t[8], &t[9], 0, 0, t[0]->Xsize, t[0]->Ysize, "extend", VIPS_EXTEND_COPY, NULL))
	{
		g_object_unref(base);
		return 1;
	}

	// Blend watermark with original image
	if (vips_ifthenelse(t[4], t[9], t[0], out, "blend", TRUE, NULL))
	{
		g_object_unref(base);
		return 1;
	}

	g_object_unref(base);
	return 0;
}

/**
 * Add band to image
 */
int vips_add_band(VipsImage *in, VipsImage **out, double c)
{
#if (VIPS_MAJOR_VERSION > 8 || (VIPS_MAJOR_VERSION >= 8 && VIPS_MINOR_VERSION >= 2))
	return vips_bandjoin_const1(in, out, c, NULL);
#else
	VipsImage *base = vips_image_new();
	if (
			vips_black(&base, in->Xsize, in->Ysize, NULL) ||
			vips_linear1(base, &base, 1, c, NULL))
	{
		g_object_unref(base);
		return 1;
	}
	g_object_unref(base);
	return vips_bandjoin2(in, base, out, c, NULL);
#endif
}

/**
 * Watermark image
 */
int watermark_image_internal(VipsImage *in, VipsImage *watermark, VipsImage **out, int left, int top, double opacity)
{
	VipsImage *base = vips_image_new();
	VipsImage **t = (VipsImage **)vips_object_local_array(VIPS_OBJECT(base), 9);

	t[0] = in;
	t[1] = watermark;

	if (has_alpha_channel(watermark) == 0)
	{
		vips_add_band(watermark, &t[1], 255.0);
		// watermark is no longer in the array and won't be unreffed, so add it at the end
		t[8] = watermark;
	}

	if (opacity < 1)
	{
		if (
				vips_extract_band(t[1], &t[2], 0, "n", t[1]->Bands - 1, NULL) ||
				vips_extract_band(t[1], &t[3], t[1]->Bands - 1, "n", 1, NULL) ||
				vips_linear1(t[3], &t[4], opacity, 0, NULL) ||
				vips_bandjoin2(t[2], t[4], &t[5], NULL))
		{
			g_object_unref(base);
			return 1;
		}
	}
	else if (vips_copy(t[1], &t[5], NULL))
	{
		g_object_unref(base);
		return 1;
	}

	if (
			vips_composite2(
					t[0], t[5], &t[6], VIPS_BLEND_MODE_OVER,
					"x", left, "y", top, NULL) ||
			vips_cast(t[6], &t[7], vips_image_get_format(in), NULL))
	{
		g_object_unref(base);
		return 1;
	}

	int res;
	if (!vips_image_hasalpha(in) && vips_image_hasalpha(t[7]))
	{
		res = vips_extract_band(t[7], out, 0, "n", t[7]->Bands - 1, NULL);
	}
	else
	{
		res = vips_copy(t[7], out, NULL);
	}

	g_object_unref(base);
	return 0;
}

/**
 * Watermark image adaptive
 */
int watermark_image_adaptive(VipsImage *in, VipsImage *sub, VipsImage **out, int left, int top, float opacity, int horizontalCenter, int verticalCenter, int xRatio, int yRatio, int relativePosition)
{
	// resize sub image
	if (xRatio > 0 && xRatio <= 100)
	{
		VipsImage *tmp = NULL;
		if (vips_thumbnail_image(sub, &tmp, in->Xsize * xRatio / 100, "height", in->Ysize, NULL))
		{
			if (tmp != NULL)
			{
				g_object_unref(tmp);
			}
			g_object_unref(sub);
			return 1;
		}
		g_object_unref(sub);
		sub = tmp;
	}
	else if (yRatio > 0 && yRatio <= 100)
	{
		VipsImage *tmp = NULL;
		if (vips_thumbnail_image(sub, &tmp, in->Xsize, "height", in->Ysize * yRatio / 100, NULL))
		{
			if (tmp != NULL)
			{
				g_object_unref(tmp);
			}
			g_object_unref(sub);
			return 1;
		}
		g_object_unref(sub);
		sub = tmp;
	}
	int x = 0, y = 0;
	if (horizontalCenter)
	{
		x = (in->Xsize - sub->Xsize) / 2;
	}
	else
	{
		x = watermark_x_fix(in, sub, left, relativePosition);
	}
	if (verticalCenter)
	{
		y = (in->Ysize - sub->Ysize) / 2;
	}
	else
	{
		y = watermark_y_fix(in, sub, top, relativePosition);
	}
	return watermark_image_internal(in, sub, out, x, y, opacity);
}

/**
 * Watermark image
 */
int vips_watermark_image(VipsImage *in, VipsImage *sub, VipsImage **out, WatermarkImageOptions *o)
{
	return watermark_image_adaptive(in, sub, out, o->Left, o->Top, o->Opacity, o->HorizontalCenter, o->VerticalCenter, o->XRatio, o->YRatio, o->RelativePosition);
}

/**
 * Hybrid watermark
 */
int vips_hybrid_image(VipsImage *in, VipsImage *sub, VipsImage **out, HybridWatermarkOptions *o)
{
	VipsImage *base = vips_image_new();
	VipsImage **t = (VipsImage **)vips_object_local_array(VIPS_OBJECT(base), 8);

	// Add in and sub for unreffing and later use
	t[0] = in;
	t[1] = sub;

	// Add alpha channel if missing
	if (has_alpha_channel(in) == 0)
	{
		vips_add_band(in, &t[0], 255.0);
		// in is no longer in the array and won't be unreffed, so add it at the end
		t[6] = in;
	}
	if (has_alpha_channel(sub) == 0)
	{
		vips_add_band(sub, &t[1], 255.0);
		// sub is no longer in the array and won't be unreffed, so add it at the end
		t[7] = sub;
	}

	// Generate text watermark
	if (
			vips_text(&t[4], o->Text,
								"dpi", o->DPI,
								"font", o->Font,
								"align", o->TextAlign,
								"rgba", 1,
								NULL))
	{
		g_object_unref(base);
		return 1;
	}

	// Determine text + image watermark direction and composite
	VipsDirection direction = VIPS_DIRECTION_HORIZONTAL;
	if (o->PositionType == 3 || o->PositionType == 4)
	{
		direction = VIPS_DIRECTION_VERTICAL;
	}
	int result = 0;
	if (o->PositionType == 2 || o->PositionType == 4)
	{
		result = vips_join(t[1], t[4], &t[5], direction, "expand", 1, "shim", o->Gap, "align", o->HybridAlign, NULL);
	}
	else if(o->PositionType == 1 || o->PositionType == 3)
	{
    	result = vips_join(t[4], t[1], &t[5], direction, "expand", 1, "shim", o->Gap, "align", o->HybridAlign, NULL);
    }
	else
	{
	    int left = (t[1]->Xsize - t[4]->Xsize) / 2;
	    int top = (t[1]->Ysize - t[4]->Ysize) / 2;
        if (left >= 0 && top >= 0)
        {
	        result = vips_composite2(t[1], t[4], &t[5], VIPS_BLEND_MODE_OVER, "x", left, "y", top, NULL);
        }
        else
        {
            g_object_unref(base);
            return 1001;
        }
	}

	if (result)
	{
		g_object_unref(base);
		return 1;
	}

	// Create copies for watermarking
	VipsImage *tmpIn, *tmpSub;
	vips_copy(t[0], &tmpIn, NULL);
	vips_copy(t[5], &tmpSub, NULL);

	// Apply watermark with adaptive positioning
	if (watermark_image_adaptive(tmpIn, tmpSub, out, o->Left, o->Top, o->Opacity, o->HorizontalCenter, o->VerticalCenter, o->XRatio, 0, o->RelativePosition))
	{
		g_object_unref(base);
		return 1;
	}

	g_object_unref(base);
	return 0;
}

/**
 * Clear image object
 */
void
clear_image(VipsImage **in)
{
  if (G_IS_OBJECT(*in))
    g_clear_object(in);
}
