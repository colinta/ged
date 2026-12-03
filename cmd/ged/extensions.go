package main

import (
	"fmt"
	"io"

	"github.com/colinta/ged/internal/extension"
)

func runExtensionCommand(args []string, output io.Writer) error {
	if len(args) != 3 || args[0] != "install" {
		return fmt.Errorf("usage: ged extension install <yaml|toml> <vMAJOR.MINOR.PATCH>")
	}
	if err := extension.Install(args[1], args[2]); err != nil {
		return err
	}
	_, err := fmt.Fprintf(output, "Installed signed %s extension %s.\n", args[1], args[2])
	return err
}
