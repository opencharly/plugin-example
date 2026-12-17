// Package exampleprobe is the reference plugin candy: it serves the `exampleprobe` check
// verb (a deterministic pass-with-marker probe) on the sdk/kit check-verb contract. The same
// server is COMPILED INTO charly in-process (charly imports this package and registers
// NewCheckVerb()/NewMeta() via plugins_generated.go) or served OUT-OF-PROCESS by cmd/serve
// through transport.Main (D-PROTO-3).
package exampleprobe

import (
	"context"
	"embed"
	"fmt"
	"os"

	"github.com/opencharly/plugin-example/candy/plugin-example/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the exampleprobe verb as a kit.CheckVerbProvider for compiled-in
// registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:exampleprobe (plugin_input #ExampleprobeInput) + the embedded CUE
// schema, via sdk.NewMeta — the ONE meta a kit verb serves (charly's compiled-in
// registerCompiledCheckVerb reads it via Describe; the fetched placement's Describe answers the
// same capability over gRPC).
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "exampleprobe", InputDef: "#ExampleprobeInput"}},
		schemaFS)
}

// server is the plugin's CharlyServer: sdk.Meta answers `describe`, sdk.CheckRow answers the
// method table's `check` row from the validated #CheckInput and runs the same NewCheckVerb() the
// compiled-in placement calls. Every other row refuses as unimplemented.
type server struct {
	*sdk.Meta
	*sdk.CheckRow
}

// NewServer is the plugin's CharlyServer for the fetched (out-of-process) placement: the one
// constructor cmd/serve passes to transport.Main.
func NewServer() pb.CharlyServer {
	return server{NewMeta(), sdk.NewCheckRow(NewCheckVerb())}
}

type verb struct{}

func (verb) Reserved() string { return "exampleprobe" }

// RunVerb handles the `exampleprobe` verb: a deterministic pass echoing plugin_input.marker
// (so a bed asserts the value round-trips author -> provider -> result; an empty marker
// falls back to "exampleprobe-ok"). It decodes into the CUE-GENERATED params.ExampleprobeInput,
// never a hand-parsed map.
func (verb) RunVerb(_ context.Context, _ kit.CheckContext, step *spec.Step) spec.CheckOutput {
	var in params.ExampleprobeInput
	fields, _ := step.Input.(map[string]any)
	kit.DecodeInput(fields, &in)
	marker := in.Marker
	if marker == "" {
		marker = "exampleprobe-ok"
	}
	return kit.Observe(marker)
}

// CLIMain is this plugin's command mode: a verb serves the `check` row and has no command of its
// own, so it refuses loudly rather than reporting success for work it never did.
func CLIMain(args []string) int {
	fmt.Fprintf(os.Stderr, "plugin-example: no command mode (asked with %v); a verb serves the `check` row\n", args)
	return 2
}
