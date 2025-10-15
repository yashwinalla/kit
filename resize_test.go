package image

import (
	"bytes"
	"image"
	"image/jpeg"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResize(t *testing.T) {
	StartupVips(Config{
		ReportLeaks:  true,
		CacheTrace:   true,
		CollectStats: true,
	})

	defer ShutdownVips()

	f, err := os.Open(testJpgPath)
	if err != nil {
		require.NoError(t, err)
	}
	defer func(f *os.File) {
		err := f.Close()
		require.NoError(t, err)
	}(f)
	img, _, err := image.Decode(f)

	buf := &bytes.Buffer{}
	err = jpeg.Encode(buf, img, nil)
	assert.NoError(t, err)

	_, err = Resize(buf, 0.5)
	assert.NoError(t, err)
}

func TestResizeWithVScale(t *testing.T) {
	StartupVips(Config{
		ReportLeaks:  true,
		CacheTrace:   true,
		CollectStats: true,
	})

	defer ShutdownVips()

	f, err := os.Open(testJpgPath)
	if err != nil {
		require.NoError(t, err)
	}
	defer func(f *os.File) {
		err := f.Close()
		require.NoError(t, err)
	}(f)
	img, _, err := image.Decode(f)

	buf := &bytes.Buffer{}
	err = jpeg.Encode(buf, img, nil)
	assert.NoError(t, err)

	_, err = ResizeWithVScale(buf, 0.5, 1.5)
	assert.NoError(t, err)
}
