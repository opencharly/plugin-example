// Package exampleprobe is the reference plugin candy: it serves the `exampleprobe` check
// verb (a deterministic pass-with-marker probe) on the sdk/kit check-verb contract. It is
// compiled INTO charly in-process (charly imports this package and registers
// NewCheckVerb()/NewMeta() via plugins_generated.go).
package exampleprobe

import (
	"context"
	"embed"

	"github.com/opencharly/plugin-example/candy/plugin-example/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/spec"
)

//go:embed schema/*.cue
var schemaFS embed.FS

// NewCheckVerb returns the exampleprobe verb as a kit.CheckVerbProvider for compiled-in
// registration.
func NewCheckVerb() kit.CheckVerbProvider { return verb{} }

// NewMeta advertises verb:exampleprobe (plugin_input #ExampleprobeInput) + the embedded CUE
// schema, via sdk.NewMeta — the ONE meta a kit verb serves (charly's compiled-in
// registerCompiledCheckVerb reads it via Describe); the verb is compiled-in only.
func NewMeta() *sdk.Meta {
	return sdk.NewMeta(
		[]sdk.ProvidedCapability{{Class: "verb", Word: "exampleprobe", InputDef: "#ExampleprobeInput"}},
		schemaFS)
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
