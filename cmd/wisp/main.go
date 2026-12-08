// Command wisp is the attention-queue CLI.
package main

import (
	"os"

	"wisp/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
