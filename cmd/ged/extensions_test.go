package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtensionsNeverDiscoverPATH(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	bin := filepath.Join(dir, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(dir, "executed")
	fake := "#!/bin/sh\ntouch '" + marker + "'\n"
	for _, name := range []string{"ged-yaml", "ged-toml", "ged-evil"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(fake), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	for _, command := range []string{"yaml", "toml", "pp/evil"} {
		var out bytes.Buffer
		err := run([]string{command}, strings.NewReader("{}"), &out, &out)
		if err == nil {
			t.Fatalf("accepted uninstalled extension %s", command)
		}
	}
	if _, err := os.Stat(marker); !os.IsNotExist(err) {
		t.Fatal("executed a PATH extension")
	}
}

func TestExtensionExplainDoesNotExecute(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--explain", "yaml/4/safe"}, strings.NewReader(""), &out, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "validate JSON-like YAML") {
		t.Fatal(out.String())
	}
}

func TestExtensionInstallArguments(t *testing.T) {
	for _, args := range [][]string{
		{"extension"}, {"extension", "install"}, {"extension", "install", "evil", "v0.1.0"},
		{"extension", "install", "yaml", "../bad"}, {"extension", "install", "yaml", "latest"},
	} {
		var out bytes.Buffer
		if err := run(args, strings.NewReader(""), &out, &out); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
}
