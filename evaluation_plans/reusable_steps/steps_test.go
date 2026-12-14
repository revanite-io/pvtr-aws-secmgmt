package reusable_steps

import (
	"testing"

	"github.com/gemaraproj/go-gemara"

	"github.com/revanite-io/pvtr-aws-secmgmt/data"
)

func TestNotImplemented(t *testing.T) {
	result, message, _ := NotImplemented(data.Payload{})
	if result != gemara.NotRun {
		t.Errorf("result = %v, want %v", result, gemara.NotRun)
	}
	if message == "" {
		t.Error("message is empty, want an explanation")
	}
}
