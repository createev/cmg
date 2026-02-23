package main

import (
	"fmt"
	"os"

	"codemagic/internal/cli"
)

func main() {
	root := cli.NewRootCmd()
	if err := root.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(cli.ResolveExitCode(err))
	}
}
