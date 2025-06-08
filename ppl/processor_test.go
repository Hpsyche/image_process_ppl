package pplvips

import (
	"fmt"
	"os"
	"testing"

	pplModels "github.com/hpsyche/image-process-ppl/models"
	"github.com/hpsyche/image-process-ppl/vips"
)

const testImg = "/Users/zihao.fu/Pictures/img_test/lena.jpg"

func getData() ([]byte, error) {
	return os.ReadFile(testImg)
}

func TestExtractMeta(t *testing.T) {
	p := NewProcessor()
	data, err := getData()
	if err != nil {
		return
	}
	meta, err := p.Metadata(data)
	if err != nil {
		return
	}
	fmt.Println(meta.Metadata, err)
}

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
	resMeta, err := p.Process(meta, &pplModels.ImageProcessInfo{
		FlowInfos: []*pplModels.FlowInfo{
			{
				Type: pplModels.ProcessTypeResize,
				Resize: &pplModels.Resize{
					Type:  pplModels.ResizeByWidth,
					Width: 400,
				},
			},
			{
				Type: pplModels.ProcessTypeCrop,
				Crop: &pplModels.Crop{
					Width:  100,
					Height: 200,
					Center: true,
				},
			},
		},
		Export: vips.ExportConfig{
			Type: vips.WEBP,
		},
	})
	if err != nil {
		return
	}
	fmt.Println(resMeta.Metadata, err)
	os.WriteFile("res.jpg", resMeta.Data, 0777)
}
