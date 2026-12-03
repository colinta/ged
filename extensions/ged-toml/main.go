// ged-toml is an official ged document formatter (extension protocol 1).
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/colinta/ged/extensions/ged-toml/internal/format"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, output io.Writer) error {
	if len(args) != 0 {
		return fmt.Errorf("pp/toml accepts no options")
	}
	scanner := bufio.NewScanner(input)
	scanner.Buffer(make([]byte, 4096), 64<<20)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	result, err := format.NewTOMLRule().ApplyDocument(lines)
	if err != nil {
		return err
	}
	if len(result) == 0 {
		return nil
	}
	_, err = io.WriteString(output, strings.Join(result, "\n")+"\n")
	return err
}
