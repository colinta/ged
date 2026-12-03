// ged-yaml is an official ged document formatter (extension protocol 1).
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/colinta/ged/extensions/ged-yaml/internal/format"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader, output io.Writer) error {
	indent, safe, widthSet := 2, false, false
	for _, arg := range args {
		if arg == "safe" {
			if safe {
				return fmt.Errorf("pp/yaml: duplicate safe option")
			}
			safe = true
			continue
		}
		n, err := strconv.Atoi(arg)
		if err != nil || n < 2 || n > 1024 || widthSet {
			return fmt.Errorf("pp/yaml: expected one space indentation width (2–1024) and optional safe")
		}
		indent, widthSet = n, true
	}
	r := format.NewYAMLRule(indent)
	if safe {
		r = format.NewSafeYAMLRule(indent)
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
	result, err := r.ApplyDocument(lines)
	if err != nil {
		return err
	}
	if len(result) == 0 {
		return nil
	}
	_, err = io.WriteString(output, strings.Join(result, "\n")+"\n")
	return err
}
