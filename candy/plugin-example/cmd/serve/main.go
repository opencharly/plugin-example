// Command serve is the plugin as a process of its own: it serves the plugin's rows of the Charly
// service on the descriptor core inherits to it (D-PROTO-2).
package main

import (
	exampleprobe "github.com/opencharly/plugin-example/candy/plugin-example"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Main(exampleprobe.NewServer(), exampleprobe.CLIMain) }
