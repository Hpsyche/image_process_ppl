// Package pplvips provides image processing functionality based on libvips
package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/utils"
	"github.com/hpsyche/image-process-ppl/vips"
)

// Processor is the core structure for image processing operations
type Processor struct{}

// NewProcessor initializes and returns a new Processor instance
func NewProcessor() *Processor {
	return &Processor{}
}

// Metadata retrieves basic metadata information from the image
// including format, width, height, and file size
func (f *Processor) Metadata(data []byte) (*pplModels.ImageInfo, error) {
	var metadata vips.ImageMeta
	var err error
	metadata, err = vips.NewImage(data).Meta()
	if err != nil {
		return nil, utils.ErrParseImageMeta
	}
	return &pplModels.ImageInfo{
		Data: data,
		Metadata: &pplModels.ImageMeta{
			Format: metadata.Type,
			Width:  metadata.Width,
			Height: metadata.Height,
			Size:   len(data),
		},
	}, nil
}

// Process executes the image processing pipeline
// Performs multiple image processing operations in sequence based on processInfo configuration
// Supported operations include: resize, crop, rotate, blur, watermark, etc.
func (f *Processor) Process(imageInfo *pplModels.ImageInfo, processInfo *pplModels.ImageProcessInfo) (*pplModels.ImageInfo, error) {
	if imageInfo.Metadata.Format == vips.UNKNOWN {
		return nil, utils.ErrUnknownImageType
	}
	vipsInfo, err := vips.DecodeWithKnownTargetType(imageInfo.Data, processInfo.Export.Type)
	if err != nil {
		return nil, err
	}
	defer vipsInfo.Clear()

	exportCfg := processInfo.Export
	if exportCfg.AutoRotate {
		// Normalize orientation before any geometry-sensitive step so resize/crop/watermark
		// all work on the display orientation instead of the stored pixel matrix.
		vipsInfo.AutoRotate()
		if vipsInfo.Error != nil {
			return nil, vipsInfo.Error
		}
		vipsInfo.Meta.Width = int(vipsInfo.Image.Xsize)
		vipsInfo.Meta.Height = int(vipsInfo.Image.Ysize)
		// The image has already been normalized for geometry-sensitive steps.
		exportCfg.AutoRotate = false
	}

	// Generate processing job information
	pplJobInfo := f.generatePPLJobInfo(processInfo.FlowInfos)
	// Execute each processing operation in sequence
	for idx, processor := range pplJobInfo.ppl {
		if !processor.Support(vipsInfo.Meta.Type) {
			continue
		}
		jobIdx := pplJobInfo.jobIdx[idx]
		if jobIdx >= len(processInfo.FlowInfos) || processInfo.FlowInfos[jobIdx] == nil {
			continue
		}
		err = processor.Process(vipsInfo, processInfo.FlowInfos[jobIdx])
		if err != nil {
			return nil, vipsInfo.Error
		}
		// Update image dimensions after processing
		vipsInfo.Meta.Width = int(vipsInfo.Image.Xsize)
		vipsInfo.Meta.Height = int(vipsInfo.Image.Ysize)
	}
	// Save the processed image
	res, err := vipsInfo.Save(exportCfg)
	if err != nil {
		return nil, err
	}
	if exportCfg.Type != vips.UNKNOWN {
		vipsInfo.Meta.Type = exportCfg.Type
	}
	return &pplModels.ImageInfo{
		Data: res,
		Metadata: &pplModels.ImageMeta{
			Width:  vipsInfo.Meta.Width,
			Height: vipsInfo.Meta.Height,
			Size:   len(res),
			Format: vipsInfo.Meta.Type,
		},
	}, nil
}

// generatePPLJobInfo creates processing pipeline information based on the task list
// Returns a structure containing processors and their corresponding task indices
func (f *Processor) generatePPLJobInfo(pplJobs []*pplModels.FlowInfo) *PPLJobInfo {
	ppl := make([]Base, 0)
	jobIdx := make([]int, 0)
	for idx, job := range pplJobs {
		// Create corresponding processor based on task type
		switch job.Type {
		case pplModels.ProcessTypeResize:
			ppl = append(ppl, new(Resize))
		case pplModels.ProcessTypeCrop:
			ppl = append(ppl, new(Crop))
		case pplModels.ProcessTypeAspectRatio:
			ppl = append(ppl, new(AspectRatio))
		case pplModels.ProcessTypeRotate:
			ppl = append(ppl, new(Rotate))
		case pplModels.ProcessTypeBlur:
			ppl = append(ppl, new(Blur))
		case pplModels.ProcessTypeTextWatermark:
			ppl = append(ppl, new(TextWatermark))
		case pplModels.ProcessTypeImageWatermark:
			ppl = append(ppl, new(ImageWatermark))
		case pplModels.ProcessTypeHybridWatermark:
			ppl = append(ppl, new(HybridWatermark))
		case pplModels.ProcessTypeRound:
			ppl = append(ppl, new(Round))
		case pplModels.ProcessTypeColorSpace:
			ppl = append(ppl, new(ColorSpace))
		default:
			continue
		}
		jobIdx = append(jobIdx, idx)
	}
	return &PPLJobInfo{
		jobIdx: jobIdx,
		ppl:    ppl,
	}
}
