package exampleprobe

import (
	"context"
	"testing"

	"github.com/opencharly/spec/spec"
)

// TestExampleprobeVerb pins the verb's one observation: a pass echoing plugin_input.marker,
// and the default marker when the input carries none.
func TestExampleprobeVerb(t *testing.T) {
	t.Run("marker round-trips", func(t *testing.T) {
		res := verb{}.RunVerb(context.Background(), nil, &spec.Step{Input: map[string]any{"marker": "unit-marker"}})
		if res.ExitStatus != 0 || res.Stdout != "unit-marker" {
			t.Fatalf("RunVerb = %+v, want exit 0 and stdout unit-marker", res)
		}
	})
	t.Run("empty input falls back to the default marker", func(t *testing.T) {
		res := verb{}.RunVerb(context.Background(), nil, &spec.Step{})
		if res.ExitStatus != 0 || res.Stdout != "exampleprobe-ok" {
			t.Fatalf("RunVerb = %+v, want exit 0 and stdout exampleprobe-ok", res)
		}
	})
}
