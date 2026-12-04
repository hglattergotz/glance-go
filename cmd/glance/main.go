// Command glance is the wall-display server and the operator CLI.
package main

import (
	"os"
	_ "time/tzdata"

	"github.com/hglattergotz/glance-go/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdout, os.Stderr))
}
