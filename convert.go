package image

import (
	"bytes"
	"fmt"
	"io"

	"github.com/davidbyttow/govips/v2/vips"
)

const fullQuality = 75

//ConvertToWebp converts an image to webp format.
func ConvertToWebp(image io.Reader) (io.Reader, *vips.ImageMetadata, error) {
	img, err := vips.NewImageFromReader(image)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create new image: %w", err)
	}

	img, err = resizeToFormat(img, MaxResolution, MaxResolution)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to resize to format: %w", err)
	}
	defer img.Close()
	converted, metadata, err := img.ExportWebp(&vips.WebpExportParams{
		StripMetadata:   false,
		Quality:         fullQuality,
		ReductionEffort: 1,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to export to webp: %w", err)
	}

	res := bytes.NewReader(converted)
	return res, metadata, nil
}
