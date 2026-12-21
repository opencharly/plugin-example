package exampleprobe

// schema_compose_test.go — the plugin's CUE module composes the way core and the params generator
// compose it, and its input definition refuses an empty marker.

import (
	"os"
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestSchemaComposesAndRefusesAnEmptyMarker(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, os.DirFS("."), "schema")
	if err != nil {
		t.Fatalf("compose the schema: %v", err)
	}
	def := schema.LookupPath(cue.ParsePath("#ExampleprobeInput"))
	if err := def.Err(); err != nil {
		t.Fatalf("#ExampleprobeInput is not defined in the composed schema: %v", err)
	}
	good := ctx.CompileString(`{marker: "exampleprobe-marker-ok"}`)
	if err := def.Unify(good).Validate(cue.Concrete(true)); err != nil {
		t.Errorf("#ExampleprobeInput refused a conforming marker: %v", err)
	}
	bad := ctx.CompileString(`{marker: ""}`)
	if err := def.Unify(bad).Validate(cue.Concrete(true)); err == nil {
		t.Error("#ExampleprobeInput accepted an empty marker — the gate is marker: string & !=\"\"")
	}
}
