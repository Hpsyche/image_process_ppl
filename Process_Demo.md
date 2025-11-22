# ImageProcess Type 图片处理类型
## Resize 缩放
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Type | ResizeType | 必选 | [1,8] | 缩放类型，可选值：<br>1: 按宽度缩放<br>2: 按高度缩放<br>3: 按长边缩放<br>4: 按短边缩放<br>5: 按小比例边缩放<br>6: 按大比例边缩放<br>7: 强制缩放<br>8: 按比例缩放 |
| CompareSize | int | 可选 | - | 比较尺寸，Type=3,4时必选 |
| Width | int | 可选 | - | 目标宽度，Type=1,5,6时必选 |
| Height | int | 可选 | - | 目标高度，Type=2,5,6时必选 |
| Stretch | bool | 可选 | - | 尺寸是否向上拉伸，默认不会将图片宽高变大 |
| ScaleRatio | float32 | 可选 | (0,100) | 缩放比例，Type=8时必选 |

## Crop 裁剪
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Width | int | 必选 | - | 裁剪宽度 |
| Height | int | 必选 | - | 裁剪高度 |
| PositionX | int | 可选 | - | 裁剪起始X坐标，Center=true时无效 |
| PositionY | int | 可选 | - | 裁剪起始Y坐标，Center=true时无效 |
| Center | bool | 可选 | - | 是否居中裁剪，默认false |
| SmartCrop | bool | 可选 | - | 是否智能裁剪，默认false |

## AspectRatio 指定宽高比
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Type | AspectRatioType | 必选 | [1,4] | 处理类型，可选值：<br>1: 居中裁剪<br>2: 添加纯色背景<br>3: 原图高斯模糊为底做背景<br>4: 智能裁剪，[算法](https://github.com/jwagner/smartcrop.js) |
| WidthRatio | int | 必选 | - | 宽度比例 |
| HeightRatio | int | 必选 | - | 高度比例 |
| RGB | []int32 | 可选 | - | 背景颜色，长度为3，Type=2时必选 |
| BlurSigma | int | 可选 | - | 高斯模糊的模糊半径，Type=3时必选 |
| BlurMarginLeft | int | 可选 | [0,100] | 模糊区域距离左边的间距，相对值，Type=3时必选 |
| BlurMarginTop | int | 可选 | [0,100]- | 模糊区域距离顶边的间距，相对值，Type=3时必选 |
| BlurHorizontalCenter | bool | 可选 | - | 原图是否在模糊区域水平居中，Type=3时必选，true时BlurMarginLeft不生效 |
| BlurVerticalCenter | bool | 可选 | - | 原图是否在模糊区域水平居中，Type=3时必选，true时BlurMarginTop不生效 |
| BlurApproximate | bool | 可选 | - | 是否使用近似模糊，以此加速模糊处理，Type=3时必选 |

## Rotate 旋转
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Angle | int | 必选 | (0,360) | 旋转角度 |

## Blur 模糊
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Sigma | int | 必选 | >0 | 正态分布的标准差 |
| Approximate | bool | 可选 | - | 是否启用近似模糊模式，以此加速模糊处理 |

## Round 圆角
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Circle | int | 必选 | - | 圆角半径 |
| Type | RoundType | 必选 | [0,1] | 圆角类型，可选值：<br>0: 内切圆<br>1: 圆角矩形 |

## ColorSpace 色彩空间调整
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Brightness | float64 | 可选 | [-250,250] | 亮度调整值 |
| Contrast | float64 | 可选 | (0,5] | 对比度调整值 |

## TextWatermark 文字水印
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| Text | string | 必选 | - | 水印文字内容 |
| RGB | []int32 | 必选 | - | 文字颜色，长度为3 |
| FontSize | int | 必选 | - | 字体大小 |
| Font | string | 可选 | - | 字体 |
| Dissolve | float32 | 可选 | [0,1] | 透明度，0代表完全透明，1代表完全不透明 |
| Angle | int | 可选 | - | 文字旋转角度 |
| TextAlign | Align | 可选 | [0,2] | 若存在多行文字，多行的对齐方式：<br>0: 左对齐<br>1: 居中<br>2: 右对齐 |
| PositionX | int | 可选 | - | 水印X坐标 |
| PositionY | int | 可选 | - | 水印Y坐标 |
| HorizontalCenter | bool | 可选 | - | 是否水平居中，true时PositionX不生效 |
| VerticalCenter | bool | 可选 | - | 是否垂直居中，true时PositionY不生效 |
| RelativePosition | bool | 可选 | - | 是否使用相对位置，true时PositionX，PositionY取值[0,100]，代表水印位置距离原图的相对偏移 |
| Replicate | bool | 可选 | - | 是否平铺 |
| HorizontalMargin | int | 可选 | - | 多个平铺水印的水平间距，Replicate为true时生效 |
| VerticalMargin | int | 可选 | - | 多个平铺水印的垂直间距，Replicate为true时生效 |
| XCount | int | 可选 | - | 平铺时同一行最多出现的水印数量，Replicate为true时生效 |
| YCount | int | 可选 | - | 平铺时同一列最多出现的水印数量，Replicate为true时生效 |

## ImageWatermark 图片水印
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| WatermarkURL | string | 必选 | - | 水印图片URL，支持本地文件链接，也支持远程HTTP/HTTPS URL |
| PositionX | int | 可选 | - | 水印X坐标 |
| PositionY | int | 可选 | - | 水印Y坐标 |
| Dissolve | float32 | 可选 | - | 透明度，0代表完全透明，1代表完全不透明 |
| HorizontalCenter | bool | 可选 | - | 是否水平居中，true时PositionX不生效 |
| VerticalCenter | bool | 可选 | - | 是否垂直居中，true时PositionY不生效 |
| RelativePosition | bool | 可选 | - | 是否使用相对位置，true时PositionX，PositionY取值[0,100]，代表水印位置距离原图的相对偏移 |

## HybridWatermark 混合水印
| 字段 | 类型 | 可选(必选) | 取值范围 | 含义 |
|------|------|-------|-------|-----------|
| WatermarkURL | string | 必选 | - | 图片水印URL |
| Text | string | 必选 | - | 文字水印内容 |
| RGB | []int32 | 可选 | - | 文字颜色，长度为3 |
| FontSize | int | 可选 | - | 字体大小 |
| Font | string | 可选 | - | 字体 |
| Dissolve | float32 | 可选 | - | 透明度，0代表完全透明，1代表完全不透明 |
| PositionX | int | 可选 | - | 水印X坐标 |
| PositionY | int | 可选 | - | 水印Y坐标 |
| HorizontalCenter | bool | 可选 | - | 是否水平居中，true时PositionX不生效 |
| VerticalCenter | bool | 可选 | - | 是否垂直居中，true时PositionY不生效 |
| RelativePosition | bool | 可选 | - | 是否使用相对位置，true时PositionX，PositionY取值[0,100]，代表水印位置距离原图的相对偏移 |
| Gap | int | 可选 | - | 文字和图片之间的间距 |
| HybridAlign | Align | 可选 | [0,2] | 混合水印对齐方式 |
| Type | HybridWatermarkType | 必选 | [1,5] | 混合水印类型，可选值：<br>1: 文字左图片右<br>2: 文字右图片左<br>3: 文字上图片下<br>4: 文字下图片上<br>5: 文字嵌入图片 |

# Examples 示例

Here are common image processing examples for reference.

这里列举了常见的图片处理调用方式，以作参考。

Taking the original image of Lena as an example, the original image (512x512):

我们以Lena的原图为例，原图(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/ori.jpg)

# Image Processing 图片处理

## Basic Processing Code 基础处理代码
```go
func TestProcess(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		return
	}
	meta, err := p.Metadata(data)
	if err != nil {
		return
	}
	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{})
	if err != nil {
		return
	}
}
```
Below are examples of `ImageProcessInfo` parameters for different processing types.

以下将展示在不同处理类型时，`ImageProcessInfo`的参数示例。

## Resize 缩放

Resize proportionally by width to 400

按宽等比缩放为400
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeResize,
            Resize: &pplModels.Resize{
                Type:  pplModels.ResizeByWidth,
                Width: 400,
            },
        },
    },
}
```
Processed image (400x400):

处理后的图片(400x400)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/resize_width_400.jpg)

Resize by the smaller scale side, ensuring both width and height are larger than specified values after proportional scaling

按宽高比较小的边缩放，此方式会确保处理后的图片等比缩放后，宽高均大于指定值
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeResize,
            Resize: &pplModels.Resize{
                Type:  pplModels.ResizeBySmallScaleSide,
                Width: 1000,
                Heigh.t: 1000,
                Stretch: true,
            },
        },
    },
}
```
Processed image (1000x1000):

处理后的图片(1000x1000)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/resize_ss_1000_1000.jpg)

Resize by the larger scale side, ensuring both width and height are smaller than specified values after proportional scaling

按宽高比较大的边缩放，此方式会确保处理后的图片等比缩放后，宽高均小于指定值
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeResize,
            Resize: &pplModels.Resize{
                Type:  pplModels.ResizeByBigScaleSide,
                Width: 300,
                Height: 300,
            },
        },
    },
}
```
Processed image (300x300):

处理后的图片(300x300)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/resize_bs_300_300.jpg)

## Crop 裁剪
Crop a 300x100 image starting from position (0,200)

从(0,200)裁剪出[300,100]的图片
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeCrop,
            Crop: &pplModels.Crop{
                PositionX: 0,
                PositionY: 200,
                Width:     300,
                Height:    100,
            },
        },
    },
}
```
Processed image (300x100):

处理后的图片(300x100)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/crop_0_200_300_100.jpg)

Center crop a 200x200 image

居中裁剪出[200,200]的图片
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeCrop,
            Crop: &pplModels.Crop{
                Width:  200,
                Height: 200,
                Center: true,
            },
        },
    },
}
```
Processed image (200x200):

处理后的图片(200x200)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/crop_center_200_200.jpg)

Smart crop a 300x200 image (effect needs optimization, principle can be referenced: https://github.com/jwagner/smartcrop.js)

智能裁剪出[300,200]的图片（效果待优化，原理可参考：https://github.com/jwagner/smartcrop.js）
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeCrop,
            Crop: &pplModels.Crop{
                Width:  300,
                Height: 200,
                Smart: true,
            },
        },
    },
}
```
Processed image (300x200):

处理后的图片(300x200)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/crop_smart_300_200.jpg)

## Aspect Ratio 指定宽高比

Center crop to 3:4 aspect ratio 

居中裁剪出3:4的图片
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeAspectRatio,
            AspectRatio: &pplModels.AspectRatio{
                Type:        pplModels.AspectRatioCenterCrop,
                WidthRatio:  3,
                HeightRatio: 4,
            },
        },
    },
}
```
Processed image (384x512):

处理后的图片(384x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/aspect_ratio_center_3_4.jpg)

Add white background, center original image, create 3:4 aspect ratio

补白底，原图居中，生成3:4的图片
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeAspectRatio,
            AspectRatio: &pplModels.AspectRatio{
                Type:        pplModels.AspectRatioAddBackGround,
                WidthRatio:  3,
                HeightRatio: 4,
                RGB:         []int32{255, 255, 255},
            },
        },
    },
}
```
Processed image (512x682):

处理后的图片(512x682)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/aspect_ratio_white_bg_3_4.jpg)

Apply Gaussian blur to background with radius 5 (approximate blur for acceleration), process image to 3:4 ratio, original image positioned 10% from top

将原图做高斯模糊做背景，模糊半径为5（近似模糊做加速），将图片处理为3:4，原图放置位置距离顶边10%）
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeAspectRatio,
            AspectRatio: &pplModels.AspectRatio{
                Type:            pplModels.AspectRatioGaussianBlurAsBack,
                WidthRatio:      3,
                HeightRatio:     4,
                BlurSigma:       5,
                BlurApproximate: true,
                BlurMarginTop:   10,
            },
        },
    },
}
```
Processed image (512x682):

处理后的图片(512x682)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/aspect_ratio_blur_3_4.jpg)

## Rotate 旋转

Rotate image 90 degrees

将图片旋转90°
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeRotate,
            Rotate: &pplModels.Rotate{
                Angle: 90,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/rotate_90.jpg)

## Blur 模糊

Add blur effect with radius 5

给图片添加模糊效果，模糊半径为5
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeBlur,
            Blur: &pplModels.Blur{
                Sigma: 5,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/blur_5.jpg)

When strong blur effect is needed, if blur radius is large, convolution computation increases and processing performance becomes poor. Therefore, you can set approximate blur effect through the `Approximate` parameter.

当需要较强的模糊效果时，如果模糊半径较大，卷积运算增大，处理性能会比较差，因此可通过`Approximate`参数，设置近似模糊的效果。
> 原理：将图片缩放到指定尺寸，添加模糊效果后再放大，以减小卷积运算量.
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeBlur,
            Blur: &pplModels.Blur{
                Sigma:       5,
                Approximate: true,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/blur_5_approximate.jpg)

## Round 圆角

Center crop to 200x200 circle

居中内切出200x200的图片
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeRound,
            Round: &pplModels.Round{
                Circle: 100,
                Type:   pplModels.InCircleRoundType,
            },
        },
    },
}
```
Processed image (200x200):

处理后的图片(200x200)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/round_incircle_100.jpg)

Apply rounded rectangle with radius 100

对图片做圆角矩阵处理，圆角半径为100
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeRound,
            Round: &pplModels.Round{
                Circle: 100,
                Type:   pplModels.RectRoundType,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/round_rect_100.jpg)

## Color Space  色彩空间调整

Increase image brightness

提升图片亮度
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeColorSpace,
            ColorSpace: &pplModels.ColorSpace{
                Brightness: 30,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/colorspace_bright_incr_30.jpg)

## Text Watermark 文字水印

Add black watermark "@hpsyche" in center position, font size 30, opacity 0.5

在居中位置添加"@hpsyche"的黑色水印，字体大小为30，透明度0.5
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeTextWatermark,
            TextWatermark: &pplModels.TextWatermark{
                Text:             "@hpsyche",
                FontSize:         30,
                Dissolve:         0.5,
                HorizontalCenter: true,
                VerticalCenter:   true,
                RGB:              []int32{0, 0, 0},
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/text_watermark.jpg)

Add white watermark "@hpsyche" at [center, 5% from bottom] relative position, font size 30, opacity 0.5

在[居中,距离底部5%]的相对位置添加"@hpsyche"的白色水印，字体大小为30，透明度0.5
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeTextWatermark,
            TextWatermark: &pplModels.TextWatermark{
                Text:             "@hpsyche",
                FontSize:         30,
                Dissolve:         0.5,
                HorizontalCenter: true,
                RelativePosition: true,
                PositionY:        -5,
                RGB:              []int32{255, 255, 255},
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/text_watermark_releative_position.jpg)

Add white watermark "@hpsyche", font size 30, opacity 0.5, rotated 45 degrees, tiled in 3 rows and 4 columns

添加"@hpsyche"的白色水印，字体大小为30，透明度0.5，旋转角度为45°，重复平铺，总共3行4列
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeTextWatermark,
            TextWatermark: &pplModels.TextWatermark{
                Text:      "@hpsyche",
                FontSize:  30,
                Dissolve:  0.15,
                Replicate: true,
                Angle:     45,
                XCount:    3,
                YCount:    4,
                RGB:       []int32{255, 255, 255}, 
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/text_watermark_replicate.jpg)

## Image Watermark 图片水印

Add GitHub logo at [center, 5% from bottom] relative position

在[居中,距离底部5%]的相对位置添加github的logo
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeImageWatermark,
            ImageWatermark: &pplModels.ImageWatermark{
                WatermarkURL:     ".https://github.com/Hpsyche/testdata/raw/main/github_logo.png",
                HorizontalCenter: true,
                RelativePosition: true,
                PositionY:        -5,
                Dissolve:         1,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/image_watermark.jpg)

## Hybrid Watermark 混合水印

Add hybrid watermark at [center, 5% from bottom] relative position:
* Text watermark: white "@hpsyche" with font size 20
* Image watermark: GitHub logo
* Image on top, text below, 5px gap between them

在[居中,距离底部5%]的相对位置添加如下混合水印：
* 文字水印部分，字体为白色的"@hpsyche"，文字大小为20；
* 图片水印部分，使用github的logo；
* 图片在上，文字在下，图片与文字相距5px；
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeHybridWatermark,
            HybridWatermark: &pplModels.HybridWatermark{
                WatermarkURL:     ".https://github.com/Hpsyche/testdata/raw/main/github_logo.png",
                HorizontalCenter: true,
                RelativePosition: true,
                PositionY:        -5,
                Dissolve:         1,
                Text:             "@hpsyche",
                FontSize:         20,
                RGB:              []int32{255, 255, 255},
                Gap:              10,
                Type:             pplModels.TextBottomImgTop,
            },
        },
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/image_watermark.jpg)

## Image Format Conversion 图片格式转换

Convert image to WEBP format, set Quality to 60, remove EXIF and other Meta information

将图片转为WEBP格式，设置Quality为60，去去除EXIF等Meta信息
```go
{
    Export: vips.ExportConfig{
        Type:          vips.WEBP,
        Quality:       60,
        StripMetadata: true,
    },
}
```
Processed image (512x512):

处理后的图片(512x512)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/quality_60.webp)

## Pipeline Processing 管道处理
Execute the following image processing:
1. Resize proportionally by width to 400
2. Add GitHub logo at [center, 5% from bottom] relative position
3. Convert to WEBP format

执行以下图片处理：
1. 将图片按宽等比缩放为400；
2. 在[居中,距离底部5%]的相对位置添加github的logo；
3. 将图片转为WEBP格式；
```go
{
    FlowInfos: []*pplModels.FlowInfo{
        {
            Type: pplModels.ProcessTypeResize,
            Resize: &pplModels.Resize{
                Type:  pplModels.ResizeByWidth,
                Width: 400,
            },
        },
        {
            Type: pplModels.ProcessTypeImageWatermark,
            ImageWatermark: &pplModels.ImageWatermark{
                WatermarkURL:     ".https://github.com/Hpsyche/testdata/raw/main/github_logo.png",
                HorizontalCenter: true,
                RelativePosition: true,
                PositionY:        -5,
                Dissolve:         1,
            },
        },
    },
    Export: vips.ExportConfig{
        Type: vips.WEBP,
    },
}
```
Processed image (400x400):

处理后的图片(400x400)：

![ori.jpg](https://github.com/Hpsyche/testdata/raw/main/mutli_process.jpg)