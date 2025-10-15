package multierror

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHandleErrCh(t *testing.T) {
	t.Run("two errors in chan", func(t *testing.T) {
		errCh := make(chan error, 2)
		errCh <- fmt.Errorf("first error")
		errCh <- fmt.Errorf("second error")
		close(errCh)
		err := HandleErrCh(errCh)
		assert.Equal(t, fmt.Errorf("2 errors: first error, second error"), err)
	})
	t.Run("no errors in chan", func(t *testing.T) {
		errCh := make(chan error, 2)
		close(errCh)
		err := HandleErrCh(errCh)
		assert.NoError(t, err)
	})
}
