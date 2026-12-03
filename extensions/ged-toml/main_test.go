package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	data, err := os.ReadFile("testdata/cli.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name   string
		Input  string
		Args   []string
		Output string
		Error  bool
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			var output bytes.Buffer
			err := run(tc.Args, strings.NewReader(tc.Input), &output)
			if tc.Error {
				if err == nil {
					t.Fatal("expected error")
				}
				if output.Len() != 0 {
					t.Fatal("partial output on failure")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if output.String() != tc.Output {
				t.Fatalf("got %q, want %q", output.String(), tc.Output)
			}
		})
	}
}
