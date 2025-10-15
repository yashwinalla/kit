package image

import (
	"bytes"
	"io"

	"github.com/davidbyttow/govips/v2/vips"
)

const (
	MaxResolution = 1980
)

// Resize resizes the image based on the scale, maintaining aspect ratio. Returns a webp format file.
func Resize(image io.Reader, scale float64) (io.Reader, error) {
	img, err := vips.NewImageFromReader(image)
	if err != nil {
		return nil, err
	}
	defer img.Close()

	err = img.Resize(scale, vips.KernelAuto)
	if err != nil {
		return nil, err
	}

	converted, _, err := img.ExportWebp(&vips.WebpExportParams{
		StripMetadata:   false,
		Quality:         fullQuality,
		Lossless:        true,
		NearLossless:    true,
		ReductionEffort: 4,
	})
	if err != nil {
		return nil, err
	}

	res := bytes.NewReader(converted)

	return res, nil
}

// ResizeWithVScale resizes the image with both horizontal and vertical scaling. Returns a webp format file.
func ResizeWithVScale(image io.Reader, hScale, vScale float64) (io.Reader, error) {
	img, err := vips.NewImageFromReader(image)
	if err != nil {
		return nil, err
	}
	defer img.Close()

	err = img.ResizeWithVScale(hScale, vScale, vips.KernelAuto)
	if err != nil {
		return nil, err
	}

	converted, _, err := img.ExportWebp(&vips.WebpExportParams{
		StripMetadata:   false,
		Quality:         fullQuality,
		Lossless:        true,
		NearLossless:    true,
		ReductionEffort: 4,
	})
	if err != nil {
		return nil, err
	}

	res := bytes.NewReader(converted)

	return res, nil
}

func resizeToFormat(img *vips.ImageRef, width, height int) (*vips.ImageRef, error) {
	var ratio float64

	if img.Width() > width || img.Height() > height {
		if img.Width() > img.Height() {
			ratio = float64(width) / float64(img.Width())
		} else {
			ratio = float64(height) / float64(img.Height())
		}

		err := img.Resize(ratio, vips.KernelLanczos2)
		if err != nil {
			return nil, err
		}
	}
	return img, nil
}
