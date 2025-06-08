package pplvips

import (
	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/vips"
)

// PPLJobInfo represents a pipeline job with its processing steps and indices
type PPLJobInfo struct {
	ppl    []Base
	jobIdx []int
}

// Base interface defines the core methods for image processing operations
type Base interface {
	// Support checks if the operation supports the given image type
	Support(vips.ImageType) bool
	// Process performs the image processing operation
	Process(*vips.VipsInfo, *pplModels.FlowInfo) error
}
