package multierror

// HandleErrCh reads all errors from chan and builds multi error result.
func HandleErrCh(ch <-chan error) error {
	multiErr := Group{}
	for err := range ch {
		multiErr.Append(err)
	}
	if len(multiErr) != 0 {
		return multiErr.Error()
	}
	return nil
}
