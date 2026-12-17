package exampleprobe

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	pb "github.com/opencharly/spec/proto"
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

// checkHeader frames one `check` call the way the transport does: the call header whose registry
// key names the verb.
func checkHeader(key string) []byte {
	return []byte(`{"call_id":"call-1","key":"` + key + `","project":"sha256:` + strings.Repeat("a", 64) + `","deadline":"60s"}`)
}

// TestNewServerServesTheCheckRow — the out-of-process placement's server answers the method
// table's `check` row from the validated #CheckInput: the marker reaches the verb's observation,
// and a call naming another verb is refused.
func TestNewServerServesTheCheckRow(t *testing.T) {
	wire := []byte(`{"config":{"marker":"wire-marker"},"venue":{"shell":{},"access":["exec","forward"]},"phase":"deployment"}`)
	out, err := NewServer().Check(context.Background(), &pb.CheckInput{Check: wire, HeaderJson: checkHeader("verb:exampleprobe")})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(out.GetErrorJson()) != 0 {
		t.Fatalf("Check #Error reply: %s", out.GetErrorJson())
	}
	var verdict spec.CheckOutput
	if err := json.Unmarshal(out.GetCheck(), &verdict); err != nil {
		t.Fatalf("decode check output: %v", err)
	}
	if verdict.ExitStatus != 0 || verdict.Stdout != "wire-marker" {
		t.Fatalf("check output = %+v, want exit 0 and stdout wire-marker", verdict)
	}

	refused, err := NewServer().Check(context.Background(), &pb.CheckInput{Check: wire, HeaderJson: checkHeader("verb:other")})
	if err != nil {
		t.Fatalf("Check wrong key: %v", err)
	}
	if len(refused.GetErrorJson()) == 0 {
		t.Fatal("Check accepted a call naming another verb")
	}
}

// TestNewServerDescribeAdvertisesTheVerb — the fetched placement's Describe advertises the same
// capability the compiled-in NewMeta does.
func TestNewServerDescribeAdvertisesTheVerb(t *testing.T) {
	caps, err := NewServer().Describe(context.Background(), &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe: %v", err)
	}
	for _, c := range caps.GetProvided() {
		if c.GetClass() == "verb" && c.GetWord() == "exampleprobe" {
			if c.GetInputDef() != "#ExampleprobeInput" {
				t.Fatalf("InputDef = %q, want #ExampleprobeInput", c.GetInputDef())
			}
			return
		}
	}
	t.Fatal("Describe does not advertise verb:exampleprobe")
}
