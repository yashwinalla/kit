// Package multierror provides basic ability to append errors and output them as block of text with separator.
//
// var groupErr multierror.Group
// groupErr.Appendf("failed to run, got error: %v", err)
// groupErr.Appendf("email is invalid")
// groupErr.Appendf("password has to be at least %d characters", 10)
//
// str := groupErr.Output(", ")
// 'str' will contain each error string in output separated with comma and space.
// Since group is based on []error you can use it as a slice: len(grp).
package multierror

import (
	"bytes"
	"errors"
	"fmt"
)

// Group holds all the errors.
type Group []error

// Append adds an error to the Group.  If err is nil, then Group is not affected.
func (m *Group) Append(err error) {
	if err == nil {
		return
	}

	*m = append(*m, err)
}

// Appendf adds a formatted error string to the Group.
func (m *Group) Appendf(fmtstr string, args ...interface{}) {
	*m = append(*m, fmt.Errorf(fmtstr, args...))
}

// Output errors as strings separated by the separator.
func (m *Group) Output(separator string) string {
	var buf bytes.Buffer
	for i, err := range *m {
		if i != 0 {
			fmt.Fprint(&buf, separator)
		}
		fmt.Fprintf(&buf, "%v", err)
	}
	return buf.String()
}

// Error returns the groupped errors. If no errors have been appended then nil will be returned.
func (m *Group) Error() error {
	// no errors
	if len(*m) == 0 {
		return nil
	}

	// one error
	if len(*m) == 1 {
		return (*m)[0]
	}

	// multiple errors
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "%d errors: ", len(*m))
	for i, err := range *m {
		if i != 0 {
			fmt.Fprint(&buf, ", ")
		}
		fmt.Fprintf(&buf, "%v", err)
	}
	return errors.New(buf.String())
}
