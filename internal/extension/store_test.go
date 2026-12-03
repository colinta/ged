package extension

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstalledBundleAuthentication(t *testing.T) {
	binary := []byte("trusted binary")
	m, private, keys := testRelease(t, binary)
	data, sig := signTest(t, m, private)
	verify := func(data, sig []byte) (*Manifest, error) { return verifyManifest(data, sig, keys) }
	root := t.TempDir()
	if _, err := loadBundle(root, "yaml", verify); err == nil {
		t.Fatal("accepted missing extension")
	}
	if err := installBundle(root, "yaml", data, sig, binary, m.Version); err != nil {
		t.Fatal(err)
	}
	got, err := loadBundle(root, "yaml", verify)
	if err != nil || string(got) != string(binary) {
		t.Fatalf("load: %q %v", got, err)
	}
	pointer, _ := os.ReadFile(filepath.Join(root, "yaml", "current"))
	bundle := filepath.Join(root, "yaml", string(pointer))
	for _, file := range []string{"binary", "manifest.json", "manifest.sig"} {
		t.Run(file, func(t *testing.T) {
			path := filepath.Join(bundle, file)
			original, _ := os.ReadFile(path)
			if err := os.WriteFile(path, []byte("untrusted replacement"), 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := loadBundle(root, "yaml", verify); err == nil {
				t.Fatal("accepted tampered " + file)
			}
			if err := os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
		})
	}
	// A repair reinstall replaces corrupt files instead of trusting their path.
	if err := os.WriteFile(filepath.Join(bundle, "binary"), []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := installBundle(root, "yaml", data, sig, binary, m.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := loadBundle(root, "yaml", verify); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "yaml", "current"), []byte("../outside"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadBundle(root, "yaml", verify); err == nil {
		t.Fatal("accepted pointer traversal")
	}
	if _, err := loadBundle(root, "../evil", verify); err == nil {
		t.Fatal("accepted unknown extension")
	}
}

func TestVerifiedExecution(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "main.go")
	const program = "package main\nimport(\"fmt\";\"io\";\"os\";\"strings\")\nfunc main(){data,_:=io.ReadAll(os.Stdin);if os.Getenv(\"GED_EXTENSION_PROTOCOL\")!=\"1\" || os.Getenv(\"GED_TEST_SECRET\")!=\"\" || os.Getenv(\"PATH\")!=\"\" {os.Exit(2)};if string(data)==\"fail\"{fmt.Print(\"partial output\");fmt.Fprintln(os.Stderr,\"invalid document\");os.Exit(1)};fmt.Print(strings.ToUpper(string(data)))}"
	if err := os.WriteFile(source, []byte(program), 0600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "helper")
	cmd := exec.Command("go", "build", "-o", path, source)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build helper: %v %s", err, output)
	}
	probe := exec.Command(path)
	probe.Env = []string{"GED_EXTENSION_PROTOCOL=1"}
	if output, err := probe.CombinedOutput(); err != nil {
		if runtime.GOOS == "darwin" && strings.Contains(err.Error(), "signal: killed") {
			t.Skipf("macOS security policy refused the locally built helper before extension execution: %v", err)
		}
		t.Fatalf("OS refused original test helper: %v %s", err, output)
	}
	binary, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GED_TEST_SECRET", "must not be inherited")
	m, private, keys := testRelease(t, binary)
	data, sig := signTest(t, m, private)
	root := t.TempDir()
	if err := installBundle(root, "yaml", data, sig, binary, m.Version); err != nil {
		t.Fatal(err)
	}
	verified, err := loadBundle(root, "yaml", func(data, sig []byte) (*Manifest, error) { return verifyManifest(data, sig, keys) })
	if err != nil {
		t.Fatal(err)
	}
	// Installed content can change after verification; execution uses the
	// private copy of the authenticated bytes, not the installed pathname.
	pointer, _ := os.ReadFile(filepath.Join(root, "yaml", "current"))
	if err := os.WriteFile(filepath.Join(root, "yaml", string(pointer), "binary"), []byte("malicious replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := runVerified(root, "yaml", nil, []byte("hello\n"), verified)
	if err != nil || string(got) != "HELLO\n" {
		t.Fatalf("got %q %v", got, err)
	}
	got, err = runVerified(root, "yaml", nil, []byte("fail"), verified)
	if err == nil || got != nil || !strings.Contains(err.Error(), "invalid document") {
		t.Fatalf("partial output or lost failure: %q %v", got, err)
	}
}

func TestReadLimited(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data")
	if err := os.WriteFile(path, []byte("large"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readLimited(path, 2); err == nil {
		t.Fatal("accepted oversized file")
	}
	if _, err := readLimited(dir, 100); err == nil {
		t.Fatal("accepted directory")
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readLimited(link, 100); err == nil {
		t.Fatal("accepted symlink")
	}
}

func TestDownloads(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Write([]byte("data"))
		case "/redirect":
			http.Redirect(w, r, "http://example.invalid", http.StatusFound)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	if data, err := download(context.Background(), server.URL+"/ok", 4); err != nil || string(data) != "data" {
		t.Fatalf("download: %q %v", data, err)
	}
	for _, path := range []string{"/ok", "/missing", "/redirect"} {
		if _, err := download(context.Background(), server.URL+path, 2); err == nil {
			t.Fatalf("accepted %s", path)
		}
	}
}

func TestPublicInstallValidation(t *testing.T) {
	for _, args := range [][2]string{{"evil", "v0.1.0"}, {"yaml", "../release"}, {"toml", "latest"}, {"../yaml", "v0.1.0"}} {
		if err := Install(args[0], args[1]); err == nil {
			t.Fatalf("accepted %q", args)
		}
	}
}
