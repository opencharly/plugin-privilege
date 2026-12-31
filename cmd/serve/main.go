// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	privilege "github.com/opencharly/plugin-privilege"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(privilege.NewServer()) }
