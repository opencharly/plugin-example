package main_test

// main_test.go — the OUT-OF-PROCESS placement over the real transport: it builds this
// command's binary, launches it the way the host does (go-plugin with the shared handshake)
// and calls Describe and the method table's Check row over gRPC. It fails when cmd/serve
// is absent, when NewServer() stops embedding sdk.Meta/sdk.CheckRow, or when the fetched
// server stops answering the check row from the validated #CheckInput (D-PROTO-3).

import (
	"context"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	plugin "github.com/hashicorp/go-plugin"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"github.com/opencharly/spec/transport"
)

func TestOutOfProcessServerAnswersDescribeAndCheck(t *testing.T) {
	// Build the command under test (cmd/serve) into a temp dir.
	dir := t.TempDir()
	bin := filepath.Join(dir, "plugin-example-serve")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Env = append(build.Environ(), "GOWORK=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build cmd/serve: %v\n%s", err, out)
	}

	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  transport.Handshake,
		Plugins:          transport.PluginMap(nil),
		Cmd:              exec.Command(bin),
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		StartTimeout:     30 * time.Second,
	})
	defer client.Kill()
	rpcClient, err := client.Client()
	if err != nil {
		t.Fatalf("connect to the out-of-process server: %v", err)
	}
	raw, err := rpcClient.Dispense(transport.DispenseKey)
	if err != nil {
		t.Fatalf("dispense %q: %v", transport.DispenseKey, err)
	}
	conn, ok := raw.(*transport.Conn)
	if !ok {
		t.Fatalf("dispensed %T, want *transport.Conn", raw)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	caps, err := conn.Charly.Describe(ctx, &pb.Empty{})
	if err != nil {
		t.Fatalf("Describe over gRPC: %v", err)
	}
	advertised := false
	for _, c := range caps.GetProvided() {
		if c.GetClass() == "verb" && c.GetWord() == "exampleprobe" && c.GetInputDef() == "#ExampleprobeInput" {
			advertised = true
		}
	}
	if !advertised {
		t.Fatal("Describe over gRPC does not advertise verb:exampleprobe with #ExampleprobeInput")
	}

	wire := []byte(`{"config":{"marker":"grpc-marker"},"venue":{"shell":{},"access":["exec","forward"]},"phase":"deployment"}`)
	header := []byte(`{"call_id":"call-1","key":"verb:exampleprobe","project":"sha256:` + strings.Repeat("a", 64) + `","deadline":"60s"}`)
	out, err := conn.Charly.Check(ctx, &pb.CheckInput{Check: wire, HeaderJson: header})
	if err != nil {
		t.Fatalf("Check over gRPC: %v", err)
	}
	if len(out.GetErrorJson()) != 0 {
		t.Fatalf("Check #Error reply over gRPC: %s", out.GetErrorJson())
	}
	var verdict spec.CheckOutput
	if err := json.Unmarshal(out.GetCheck(), &verdict); err != nil {
		t.Fatalf("decode check output: %v", err)
	}
	if verdict.ExitStatus != 0 || verdict.Stdout != "grpc-marker" {
		t.Fatalf("check output over gRPC = %+v, want exit 0 and stdout grpc-marker", verdict)
	}
}
