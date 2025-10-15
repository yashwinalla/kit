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

const (
	testJpgPath  = "data/test1.jpg"
	testWebpPath = "data/test2.webp"
)

func TestConvertToWebp(t *testing.T) {
	StartupVips(Config{
		ReportLeaks:   true,
		CacheTrace:    true,
		CollectStats:  true,
		MaxCacheFiles: 1,
		MaxCacheMem:   500 * 1024 * 1024,
		MaxCacheSize:  100,
	})

	defer ShutdownVips()

	t.Run("jpeg", func(t *testing.T) {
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

		_, _, err = ConvertToWebp(buf)
		assert.NoError(t, err)
	})
	t.Run("webp", func(t *testing.T) {
		f, err := os.Open(testWebpPath)
		if err != nil {
			require.NoError(t, err)
		}
		defer func(f *os.File) {
			err := f.Close()
			require.NoError(t, err)
		}(f)

		_, _, err = ConvertToWebp(f)
		assert.NoError(t, err)
	})
}
