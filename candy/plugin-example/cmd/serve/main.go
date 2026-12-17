// Command serve is the OUT-OF-PROCESS entrypoint for the exampleprobe verb plugin: a thin shim
// serving the importable CharlyServer over go-plugin gRPC (the SAME server compiles INTO charly
// in-process via plugins_generated.go, its default compiled-in placement).
package main

import (
	exampleprobe "github.com/opencharly/plugin-example/candy/plugin-example"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(exampleprobe.NewServer(), exampleprobe.CLIMain) }
