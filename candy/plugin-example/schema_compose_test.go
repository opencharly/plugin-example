package exampleprobe

// schema_compose_test.go — the control the served schema needs: it composes through the
// module-aware compose the host and the params generator use, and its gate def enforces the
// input rule (a non-empty marker).

import (
	"testing"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"

	"github.com/opencharly/spec/schemacompose"
)

func TestServedSchemaComposesAndEnforcesItsGate(t *testing.T) {
	ctx := cuecontext.New()
	schema, err := schemacompose.ServedSchema(ctx, schemaFS, "schema")
	if err != nil {
		t.Fatalf("compose the served schema: %v", err)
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
