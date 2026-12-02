// nalar CLI: install and update NALAR Skills in Claude Code. See internal/cli.
package main

import (
	"os"

	"nalar-ai/backend/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], cli.Env{In: os.Stdin, Out: os.Stdout, Err: os.Stderr}))
}
