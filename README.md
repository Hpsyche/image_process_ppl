[Chinese Version](./README_CN.md)

# Image Processing Pipeline

> **Description**
>
> **EN:** A libvips-powered image processing pipeline for image metadata querying, composable transformations, and browser-based preview and export workflows.
>
> **中文：** 一个基于 libvips 的高性能图像处理管道，支持图像元数据查询、可组合的处理能力，以及浏览器端预览与导出工作流。

A high-performance image processing pipeline component that provides a flexible and extensible way to process images with various operations.

## Introduction
This library provides a comprehensive set of image processing capabilities through a pipeline-based approach. It leverages the high-performance libvips library to deliver efficient image processing operations while maintaining excellent image quality.

## Features

- **Image Meta Query**: Query image information such as dimensions, EXIF data, color space mode, and frame count for animated images
- **Single Image Process**: Support for common image processing operations including quality adjustment, format conversion, scaling, cropping, aspect ratio modification, rotation, blur, watermarking, rounded corners, and color/brightness adjustments
- **Pipeline Image Process**: Custom processing workflows that dynamically generate processing nodes based on user parameters, particularly useful for real-time image processing and dynamic editing scenarios

## Supported Operations

### Format Support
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

### Image Meta
- Width: Image width
- Height: Image height
- Type: Image format type
- EXIF: Image EXIF metadata
- FrameCount: Number of frames (for animated images)

### Basic Operations
- Resize: Scale images to specified dimensions while maintaining aspect ratio by default, with options for non-proportional scaling
- Crop: Crop images within specified regions
- AspectRatio: Adjust image aspect ratio through cropping or padding
- Rotate: Image rotation
- Blur: Apply blur effects
- Round: Add rounded corners
- TextWatermark: Add text watermarks at specified positions
- ImageWatermark: Add image watermarks at specified positions
- HybridWatermark: Combine text and image watermarks with flexible positioning
- ColorSpace: Color space processing for adjusting brightness, contrast, and other color properties
- Format: Convert between supported image formats
- Quality: Adjust image quality and compression
- StripMetadata: Remove EXIF and other metadata

### Pipeline Process
Combine multiple image processing operations in sequence to create custom processing workflows.

## Installation

### System Requirements
MACOS / Ubuntu 20.04 or later 

### Image Kit Dependencies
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

### Go Environment
```bash
go get github.com/hpsyche/image-process-ppl
```

## Web Demo

This repository now includes a deployable browser demo under `frontend/` and `cmd/demo/`.

Frontend docs:

- [Frontend Demo Guide](./frontend/README.md)
- [Frontend Demo Guide (Chinese)](./frontend/README_CN.md)

Start it locally with:

```bash
go run ./cmd/demo
```

Then open `http://localhost:8080` to upload an image, compose the supported processing pipeline online, preview the result, and download the output.

You can change the listening port through `PORT`, for example:

```bash
PORT=9090 go run ./cmd/demo
```

If you need to export the frontend as static files, run:

```bash
./script/deploy_frontend.sh
```

The frontend remains plain static HTML/CSS/JS, so a separate frontend project is optional and only needed if you want standalone UI debugging.

## Quick Start

### GetImageMeta
```go
package main

import (
    "github.com/hpsyche/image-process-ppl/vips"
    "github.com/hpsyche/image-process-ppl/ppl"
    "github.com/hpsyche/image-process-ppl/pplModels"
)

func main() {
    // Create a new processor
    processor := ppl.NewProcessor()

    // Load image
    data, err := os.ReadFile("filePath")
    if err != nil {
        return
    }
    // Get image meta info
    meta, err := processor.Metadata(data)
    if err != nil {
        return
    }
    fmt.Println(meta.Metadata)
}
```

### ImageProcess
```go
package main

import (
    "github.com/hpsyche/image-process-ppl/vips"
    "github.com/hpsyche/image-process-ppl/ppl"
    "github.com/hpsyche/image-process-ppl/pplModels"
)

func main() {
    // Create a new processor
    processor := ppl.NewProcessor()

    // Load image
    data, err := os.ReadFile("filePath")
    if err != nil {
        return
    }
    // Get image meta info
    meta, err := processor.Metadata(data)
    if err != nil {
        return
    }
    // Do process operations
    resMeta, err := processor.Process(meta, &pplModels.ImageProcessInfo{
        FlowInfos: []*pplModels.FlowInfo{
            {
                // 1. resize
                Type: pplModels.ProcessTypeResize,
                Resize: &pplModels.Resize{
                    Type:  pplModels.ResizeByWidth,
                    Width: 400,
                },
            },
            {
                // 2. crop
                Type: pplModels.ProcessTypeCrop,
                Crop: &pplModels.Crop{
                    Width:  100,
                    Height: 200,
                    Center: true,
                },
            },
        },
        // 3. export to webp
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
## Process Parameter
Image Prcoess Parameters：[Process_Demo](./Process_Demo.md)

## Roadmap

- [ ] Add more image filters
- [ ] Enhanced support for animated images
- [ ] Improved documentation
- [ ] Performance benchmarks
