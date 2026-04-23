[English Version](./README.md)

# 图像处理管道

> **Description / 项目描述**
>
> **EN:** A libvips-powered image processing pipeline for image metadata querying, composable transformations, and browser-based preview and export workflows.
>
> **中文：** 一个基于 libvips 的高性能图像处理管道，支持图像元数据查询、可组合的处理能力，以及浏览器端预览与导出工作流。

一个高性能的图像处理管道组件，提供灵活且可扩展的方式来处理各种图像操作。

## 简介
该库通过基于管道的方法提供全面的图像处理功能。它利用高性能的 libvips 库来提供高效的图像处理操作，同时保持出色的图像质量。

## 特性

- **图像元数据查询**：查询图像信息，如尺寸、EXIF 数据、色彩空间模式和动画图像的帧数
- **单图像处理**：支持常见的图像处理操作，包括质量调整、格式转换、缩放、裁剪、宽高比修改、旋转、模糊、水印、圆角以及颜色/亮度调整
- **管道图像处理**：自定义处理工作流，根据用户参数动态生成处理节点，特别适用于实时图像处理和动态编辑场景

## 支持的操作

### 格式支持
- JPEG
- PNG
- WebP
- AVIF
- HEIF
- TIFF
- GIF
- BMP
- PDF
- SVG

### 图像元数据
- **Width**：图像宽度
- **Height**：图像高度
- **Type**：图像格式类型
- **EXIF**：图像 EXIF 元数据
- **FrameCount**：帧数（用于动画图像）

### 基本操作
- **Resize**：将图像缩放到指定尺寸，默认保持宽高比，可选择非等比例缩放
- **Crop**：在指定区域内裁剪图像
- **AspectRatio**：通过裁剪或填充调整图像宽高比
- **Rotate**：图像旋转
- **Blur**：应用模糊效果
- **Round**：添加圆角
- **TextWatermark**：在指定位置添加文字水印
- **ImageWatermark**：在指定位置添加图片水印
- **HybridWatermark**：结合文字和图片水印，灵活定位
- **ColorSpace**：色彩空间处理，用于调整亮度、对比度和其他颜色属性
- **Format**：在支持的图像格式之间转换
- **Quality**：调整图像质量和压缩率
- **StripMetadata**：移除 EXIF 和其他元数据

### 管道处理
按顺序组合多个图像处理操作，创建自定义处理工作流。

## 安装

### 系统要求
MACOS / Ubuntu 20.04 或更高版本

### 图像工具依赖
MACOS:
```bash
brew install libvips
```

Ubuntu:
```bash
chmod +x install.sh && sudo ./install.sh
```

Docker:
```bash
docker build -t image_process_v1 Dockerfile
```

### Go 环境
```bash
go get github.com/hpsyche/image-process-ppl
```

## 在线 Demo

仓库现在内置了一个可部署的浏览器演示，前端资源位于 `frontend/`，服务入口位于 `cmd/demo/`。

前端说明文档：

- [前端 Demo 说明](./frontend/README_CN.md)
- [Frontend Demo Guide](./frontend/README.md)

本地启动方式：

```bash
go run ./cmd/demo
```

启动后访问 `http://localhost:8080`，即可上传图片、组合这个工程支持的处理链能力、在线预览处理结果并下载输出文件。

如需修改端口，可通过 `PORT` 环境变量指定，例如：

```bash
PORT=9090 go run ./cmd/demo
```

如果你需要把前端静态资源单独导出，可以执行：

```bash
./script/deploy_frontend.sh
```

前端本身仍然是纯静态 HTML/CSS/JS，所以独立前端工程只是可选项，通常只在单独调试 UI 时才需要。

## 快速开始

### 获取图像元数据
```go
package main

import (
    "github.com/hpsyche/image-process-ppl/vips"
    "github.com/hpsyche/image-process-ppl/ppl"
    "github.com/hpsyche/image-process-ppl/pplModels"
)

func main() {
    // 创建新的处理器
    processor := ppl.NewProcessor()

    // 加载图像
    data, err := os.ReadFile("filePath")
    if err != nil {
        return
    }
    // 获取图像元数据信息
    meta, err := processor.Metadata(data)
    if err != nil {
        return
    }
    fmt.Println(meta.Metadata)
}
```

### 图像处理
```go
package main

import (
    "github.com/hpsyche/image-process-ppl/vips"
    "github.com/hpsyche/image-process-ppl/ppl"
    "github.com/hpsyche/image-process-ppl/pplModels"
)

func main() {
    // 创建新的处理器
    processor := ppl.NewProcessor()

    // 加载图像
    data, err := os.ReadFile("filePath")
    if err != nil {
        return
    }
    // 获取图像元数据信息
    meta, err := processor.Metadata(data)
    if err != nil {
        return
    }
    // 执行处理操作
    resMeta, err := processor.Process(meta, &pplModels.ImageProcessInfo{
        FlowInfos: []*pplModels.FlowInfo{
            {
                // 1. 调整大小
                Type: pplModels.ProcessTypeResize,
                Resize: &pplModels.Resize{
                    Type:  pplModels.ResizeByWidth,
                    Width: 400,
                },
            },
            {
                // 2. 裁剪
                Type: pplModels.ProcessTypeCrop,
                Crop: &pplModels.Crop{
                    Width:  100,
                    Height: 200,
                    Center: true,
                },
            },
        },
        // 3. 导出为 webp 格式
        Export: vips.ExportConfig{
            Type: vips.WEBP,
        },
    })
    if err != nil {
        return
    }
    os.WriteFile("targetPath", resMeta.Data, 0644)
}
```

## 处理参数
图片处理参数含义：[Process_Demo](./Process_Demo.md)

## 路线图

- [ ] 添加更多图像滤镜
- [ ] 增强对动画图像的支持
- [ ] 改进文档
- [ ] 性能基准测试
