/**
 * vips.h
 * C language interface for libvips image processing library
 */

#ifndef VIPS_H
#define VIPS_H

// ==================== Header Files ====================
#include <stdlib.h>
#include <string.h>
#include <vips/vips.h>
#include <vips/foreign.h>
#include <vips/vips7compat.h>
#include <vips/vector.h>

// ==================== Version Compatibility Macros ====================
#if (VIPS_MAJOR_VERSION == 7 && VIPS_MINOR_VERSION < 41)
#define VIPS_ANGLE_D0 VIPS_ANGLE_0
#define VIPS_ANGLE_D90 VIPS_ANGLE_90
#define VIPS_ANGLE_D180 VIPS_ANGLE_180
#define VIPS_ANGLE_D270 VIPS_ANGLE_270
#endif

// ==================== Common Macros ====================
#define INT_TO_GBOOLEAN(bool) (bool > 0 ? TRUE : FALSE)
#define min(a, b) ((a) < (b) ? (a) : (b))
#define IMGPROXY_META_ICC_NAME "imgproxy-icc-profile"
#define VIPS_META_PALETTE_BITS_DEPTH "palette-bit-depth"

// ==================== Enums ====================
enum types {
    UNKNOWN = 0,
    JPEG,    // JPEG image format
    WEBP,    // WebP image format
    PNG,     // PNG image format
    TIFF,    // TIFF image format
    GIF,     // GIF image format
    PDF,     // PDF document
    SVG,     // SVG vector graphics
    MAGICK,  // ImageMagick format
    HEIF,    // High Efficiency Image Format
    AVIF,    // AV1 Image File Format
    BMP      // Bitmap image format
};

// ==================== Structure Definitions ====================
typedef struct {
    const char *Text;  // Watermark text content
    const char *Font;  // Font name for the text
} WatermarkTextOptions;

typedef struct {
    int Left;              // Left position
    int Top;               // Top position
    int Width;             // Width of watermark
    int DPI;               // Dots per inch
    int MarginLeft;        // Left margin
    int MarginTop;         // Top margin
    int XCount;            // Number of repetitions in X direction
    int YCount;            // Number of repetitions in Y direction
    int XTextRatio;        // Text ratio in X direction
    int NoReplicate;       // Disable replication
    float Opacity;         // Watermark opacity
    float Rotation;        // Rotation angle
    int HorizontalCenter;  // Center horizontally
    int VerticalCenter;    // Center vertically
    VipsAlign TextAlign;   // Text alignment
    double Background[3];  // Background color (RGB)
    int RelativePosition;  // Use relative positioning
} WatermarkOptions;

typedef struct {
    int Left;              // Left position
    int Top;               // Top position
    float Opacity;         // Watermark opacity
    int HorizontalCenter;  // Center horizontally
    int VerticalCenter;    // Center vertically
    int XRatio;            // X ratio for scaling
    int YRatio;            // Y ratio for scaling
    int RelativePosition;  // Use relative positioning
} WatermarkImageOptions;

typedef struct {
    const char *Text;      // Watermark text content
    const char *Font;      // Font name for the text
    VipsAlign TextAlign;   // Text alignment
    int DPI;               // Dots per inch
    float Opacity;         // Watermark opacity
    int Left;              // Left position
    int Top;               // Top position
    int HorizontalCenter;  // Center horizontally
    int VerticalCenter;    // Center vertically
    int PositionType;      // Position type
    int Gap;               // Gap between elements
    int XRatio;            // X ratio for scaling
    VipsAlign HybridAlign; // Hybrid alignment
    int RelativePosition;  // Use relative positioning
} HybridWatermarkOptions;

typedef struct {
    int strip_all;           // Strip all metadata
    int keep_exif_copyright; // Keep EXIF copyright information
    int keep_animation;      // Keep animation information
} VipsStripOptions;

// ==================== Global Variables ====================
extern const char *circleFmt;        // SVG circle format string
extern const char *roundedRectFmt;   // SVG rounded rectangle format string
extern VipsArrayDouble *whiteBackground;  // White background color array

// ==================== Function Declarations ====================
// Initialization Functions
void vips_var_init(void);
#if (VIPS_MAJOR_VERSION == 7 && VIPS_MINOR_VERSION < 41)
#undef vips_init
int vips_init(const char *argv0);
#endif

// Utility Functions
unsigned long has_profile_embed(VipsImage *image);
void remove_profile(VipsImage *image);
int has_alpha_channel(VipsImage *image);
void clear_image(VipsImage **in);
VipsPCS vips_icc_get_pcs(VipsImage *in);
int vips_is_16bit(VipsInterpretation interpretation);
const char *vips_exif_tag(VipsImage *image, const char *tag);
int vips_init_image(void *buf, size_t len, int imageType, VipsImage **out, int getAnimationFirstFrame);

// Watermark Functions
int watermark_x_fix(VipsImage *ori, VipsImage *sub, int left, int relative);
int watermark_y_fix(VipsImage *ori, VipsImage *sub, int top, int relative);
int watermark_image_internal(VipsImage *in, VipsImage *watermark, VipsImage **out, int left, int top, double opacity);
int watermark_image_adaptive(VipsImage *in, VipsImage *sub, VipsImage **out, int left, int top, float opacity, int horizontalCenter, int verticalCenter, int xRatio, int yRatio, int relativePosition);
int vips_watermark(VipsImage *in, VipsImage **out, WatermarkTextOptions *to, WatermarkOptions *o);
int vips_watermark_image(VipsImage *in, VipsImage *sub, VipsImage **out, WatermarkImageOptions *o);
int vips_watermark_replicate(VipsImage *orig, VipsImage *in, VipsImage **out);
int vips_hybrid_image(VipsImage *in, VipsImage *sub, VipsImage **out, HybridWatermarkOptions *o);

// Image Processing Bridge Functions
int vips_type_find_bridge(int t);
int vips_colourspace_issupported_bridge(VipsImage *in);
int vips_colourspace_bridge(VipsImage *in, VipsImage **out, VipsInterpretation space);
int vips_type_find_save_bridge(int t);
int vips_rotate_bridge(VipsImage *in, VipsImage **out, int angle);
int vips_flip_horizontal_bridge(VipsImage *in, VipsImage **out);
int vips_autorot_bridge(VipsImage *in, VipsImage **out);
int vips_embed_bridge(VipsImage *in, VipsImage **out, int left, int top, int width, int height, int extend, double r, double g, double b);
int vips_icc_transform_bridge(VipsImage *in, VipsImage **out);

// Image Save Functions
int vips_jpegsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int interlace, int sub_sample);
int vips_pngsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int compression, int quality, int interlace, int palette, int speed);
int vips_webpsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int lossless, int smartSubSample);
int vips_tiffsave_bridge(VipsImage *in, void **buf, size_t *len);
int vips_avifsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int lossless, int speed);
int vips_heifsave_bridge(VipsImage *in, void **buf, size_t *len, int strip, int quality, int lossless);
int vips_gifsave_bridge(VipsImage *in, void **buf, size_t *len, int strip);

// Image Transform Functions
int vips_gaussblur_bridge(VipsImage *in, VipsImage **out, double sigma);
int vips_add_band(VipsImage *in, VipsImage **out, double c);
int vips_flatten_background_brigde(VipsImage *in, VipsImage **out, double r, double g, double b);
int vips_smartcrop_bridge(VipsImage *in, VipsImage **out, int width, int height);
int vips_brightness_bridge(VipsImage *in, VipsImage **out, double k);
int vips_contrast_bridge(VipsImage *in, VipsImage **out, double k);
int vips_gravity_bridge(VipsImage *in, VipsImage **out, int width, int height, double r, double g, double b);
int vips_resize_bridge(VipsImage *image, VipsImage **out, int width, int height);
int vips_resize_force_bridge(VipsImage *image, VipsImage **out, int width, int height);
int mms_vips_crop(VipsImage *image, VipsImage **out, int left, int top, int width, int height);

// Special Effects Functions
int get_and_join_image_from_SVG(VipsImage *image, VipsImage **out, char *svg);
int vips_circle(VipsImage *image, VipsImage **out, int radius);
int vips_rounded_rect(VipsImage *image, VipsImage **out, int radius);

// Metadata Functions
void *vips_strip_fn(VipsImage *in, const char *name, GValue *value, void *a);
int vips_strip(VipsImage *in, VipsImage **out, int keep_exif_copyright);
int vips_has_embedded_icc(VipsImage *in);

#endif /* VIPS_H */
