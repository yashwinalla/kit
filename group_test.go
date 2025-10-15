package multierror

import (
	"errors"
	"fmt"
	"testing"
)

func TestEmpty(t *testing.T) {
	var grp Group
	grp.Append(nil)
	grp.Append(nil)

	if grp != nil {
		t.Errorf("group is not empty, should be empty")
	}
}

func TestNoneEmpty(t *testing.T) {
	var grp Group
	grp.Append(errors.New("fail"))
	grp.Append(fmt.Errorf("fail"))

	if grp == nil {
		t.Errorf("group is empty, should be not empty")
	}
}

func TestOutput(t *testing.T) {
	var grp Group
	grp.Appendf("failed %d", 1)

	s := grp.Output(",")
	if s != "failed 1" {
		t.Errorf("got %q, want \"failed 1\"", s)
	}

	grp.Appendf("failed %d", 2)
	s = grp.Output(", ")
	if s != "failed 1, failed 2" {
		t.Errorf("got %q, want \"failed 1, failed 2\"", s)
	}

	grp.Appendf("failed %d", 3)
	s = grp.Output(", ")
	if s != "failed 1, failed 2, failed 3" {
		t.Errorf("got %q, want \"failed 1, failed 2, failed 3\"", s)
	}
}
