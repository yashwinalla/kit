package og

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteOpenGraphTemplate(t *testing.T) {
	var buf bytes.Buffer
	err := WriteOpenGraphTemplate(&buf, OpenGraphData{
		Title:       "test",
		URL:         "test.com",
		Description: "a few lines of text in description",
		Video: Video{
			URL:    "video.com",
			Height: 200,
			Width:  100,
		},
	})
	require.NoError(t, err)
	assert.Contains(t, buf.String(), "a few lines of text in description", "video.com", 200, 100)

	var buf2 bytes.Buffer
	err = WriteOpenGraphTemplate(&buf2, OpenGraphData{
		Title:       "test",
		URL:         "test.com",
		Image:       "test.image.com",
		Description: "a few lines of text in description",
	})
	require.NoError(t, err)
	assert.Contains(t, buf2.String(), "test.image.com", "a few lines of text in description")
}
