package main_test

// main_test.go — the plugin as a process of its own: it builds this command, starts it as core does
// (D-PROTO-2, one inherited descriptor), and calls `describe` and the `check` row over it.

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
	"github.com/opencharly/spec/transport"
)

// startPlugin starts bin serving on one end of a socket pair and returns the connection of the other.
func startPlugin(t *testing.T, bin string) *transport.Conn {
	t.Helper()
	fds, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("socketpair: %v", err)
	}
	coreEnd, pluginEnd := os.NewFile(uintptr(fds[0]), "core"), os.NewFile(uintptr(fds[1]), "plugin")
	conn, err := net.FileConn(coreEnd)
	_ = coreEnd.Close()
	if err != nil {
		t.Fatalf("connect the core end: %v", err)
	}
	cmd := exec.Command(bin, "serve")
	cmd.Env = []string{transport.PluginSocketEnv + "=3"}
	cmd.ExtraFiles = []*os.File{pluginEnd}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the plugin: %v", err)
	}
	_ = pluginEnd.Close()
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	plugin, err := transport.Connect(conn)
	if err != nil {
		t.Fatalf("connect to the plugin: %v", err)
	}
	t.Cleanup(func() { _ = plugin.Close() })
	return plugin
}

func TestAStartedPluginAnswersDescribeAndCheck(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "plugin-example-serve")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build cmd/serve: %v\n%s", err, out)
	}
	plugin := startPlugin(t, bin)
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	described, err := plugin.Charly.Describe(ctx, &pb.Empty{})
	if err != nil {
		t.Fatalf("describe: %v", err)
	}
	const want = `{"module":"github.com/opencharly/plugin-example/candy/plugin-example","method":{"verb":{"exampleprobe":["check"]}}}`
	if got := string(described.GetDescribe()); got != want {
		t.Fatalf("describe answered %s, want %s", got, want)
	}

	wire := []byte(`{"config":{"marker":"wire-marker"},"venue":{"shell":{},"access":["exec","forward"]},"phase":"deployment"}`)
	header := []byte(`{"call_id":"call-1","key":"verb:exampleprobe","project":"sha256:` + strings.Repeat("a", 64) + `","deadline":"60s"}`)
	out, err := plugin.Charly.Check(ctx, &pb.CheckInput{Check: wire, HeaderJson: header})
	if err != nil {
		t.Fatalf("check: %v", err)
	}
	if len(out.GetErrorJson()) != 0 {
		t.Fatalf("check answered an error: %s", out.GetErrorJson())
	}
	var verdict spec.CheckOutput
	if err := json.Unmarshal(out.GetCheck(), &verdict); err != nil {
		t.Fatalf("decode the check output: %v", err)
	}
	if verdict.ExitStatus != 0 || verdict.Stdout != "wire-marker" {
		t.Fatalf("check output = %+v, want exit 0 and stdout wire-marker", verdict)
	}
}
