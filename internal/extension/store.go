package extension

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const releaseBase = "https://github.com/colinta/ged/releases/download/extensions-"

var bundlePattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+-[a-f0-9]{64}-[0-9]+$`)

func storeRoot() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ged", "extensions"), nil
}

// Install downloads only official, explicitly versioned releases. It never
// executes downloaded content. No local path, custom URL, or trust-key override
// is accepted. Installation is explicit, including explicit downgrades.
func Install(name, version string) error {
	if !Known(name) || !ValidVersion(version) {
		return fmt.Errorf("usage: ged extension install <yaml|toml> <vMAJOR.MINOR.PATCH>")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	base := releaseBase + version + "/"
	manifest, err := download(ctx, base+"manifest.json", 64<<10)
	if err != nil {
		return err
	}
	signature, err := download(ctx, base+"manifest.sig", 64)
	if err != nil {
		return err
	}
	m, err := VerifyManifest(manifest, signature)
	if err != nil {
		return err
	}
	if m.Version != version {
		return fmt.Errorf("signed extension version does not match requested version")
	}
	a, err := m.Artifact(name, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	binary, err := download(ctx, base+a.File, a.Size)
	if err != nil {
		return err
	}
	if err := a.Verify(binary); err != nil {
		return err
	}
	root, err := storeRoot()
	if err != nil {
		return err
	}
	return installBundle(root, name, manifest, signature, binary, m.Version)
}

func installBundle(root, name string, manifest, signature, binary []byte, version string) error {
	dir := filepath.Join(root, name)
	if err := privateDir(root); err != nil {
		return err
	}
	if err := privateDir(dir); err != nil {
		return err
	}
	hash := sha256.Sum256(manifest)
	prefix := fmt.Sprintf("%s-%x-", version, hash)
	tmp, err := os.MkdirTemp(dir, prefix)
	if err != nil {
		return err
	}
	installed := false
	defer func() {
		if !installed {
			os.RemoveAll(tmp)
		}
	}()
	for file, data := range map[string][]byte{"manifest.json": manifest, "manifest.sig": signature, "binary": binary} {
		if err := os.WriteFile(filepath.Join(tmp, file), data, 0600); err != nil {
			return err
		}
	}
	// A fresh generation makes upgrades and repairs atomic without deleting
	// an active bundle. Concurrent installers publish independent generations.
	bundle := filepath.Base(tmp)
	pointer, err := os.CreateTemp(dir, ".current-")
	if err != nil {
		return err
	}
	defer os.Remove(pointer.Name())
	_, writeErr := io.WriteString(pointer, bundle)
	closeErr := pointer.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Rename(pointer.Name(), filepath.Join(dir, "current")); err != nil {
		return err
	}
	installed = true
	return nil
}

func download(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 || req.URL.Scheme != "https" {
			return fmt.Errorf("refusing extension download redirect")
		}
		return nil
	}}
	response, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("extension download: HTTP %d (%s)", response.StatusCode, url)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("extension download exceeds size limit")
	}
	return data, nil
}

func readLimited(path string, limit int64) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("extension files must be regular files, not symlinks")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("extension files must be regular files")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err == nil && int64(len(data)) > limit {
		err = fmt.Errorf("extension file exceeds size limit")
	}
	return data, err
}

func loadBundle(root, name string, verify func([]byte, []byte) (*Manifest, error)) ([]byte, error) {
	if !Known(name) {
		return nil, fmt.Errorf("unsupported extension %q", name)
	}
	dir := filepath.Join(root, name)
	pointer, err := readLimited(filepath.Join(dir, "current"), 128)
	if os.IsNotExist(err) {
		return nil, fmt.Errorf("pp/%s requires a signed extension; install with: ged extension install %s <version>", name, name)
	}
	if err != nil {
		return nil, err
	}
	if !bundlePattern.Match(pointer) {
		return nil, fmt.Errorf("invalid installed extension reference")
	}
	dir = filepath.Join(dir, string(pointer))
	manifest, err := readLimited(filepath.Join(dir, "manifest.json"), 64<<10)
	if err != nil {
		return nil, err
	}
	signature, err := readLimited(filepath.Join(dir, "manifest.sig"), 64)
	if err != nil {
		return nil, err
	}
	m, err := verify(manifest, signature)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(manifest)
	if !strings.HasPrefix(string(pointer), fmt.Sprintf("%s-%x-", m.Version, hash)) {
		return nil, fmt.Errorf("installed extension manifest does not match reference")
	}
	a, err := m.Artifact(name, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return nil, err
	}
	binary, err := readLimited(filepath.Join(dir, "binary"), a.Size)
	if err != nil {
		return nil, err
	}
	if err := a.Verify(binary); err != nil {
		return nil, err
	}
	return binary, nil
}

// Run authenticates on every invocation, then executes a private copy of the
// verified bytes, never a PATH-discovered or mutable installed executable.
// This protects against untrusted installation/download contents, not a hostile
// process already running as the current user (which could modify ged itself).
func Run(name string, args []string, input []byte) ([]byte, error) {
	root, err := storeRoot()
	if err != nil {
		return nil, err
	}
	binary, err := loadBundle(root, name, VerifyManifest)
	if err != nil {
		return nil, err
	}
	return runVerified(root, name, args, input, binary)
}

func runVerified(root, name string, args []string, input, binary []byte) ([]byte, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := privateDir(root); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(root, ".run-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "extension")
	if err := os.WriteFile(path, binary, 0500); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.WaitDelay = 2 * time.Second
	// Extensions get no shell, inherited credentials, or user PATH lookup.
	cmd.Env = []string{"GED_EXTENSION_PROTOCOL=1"}
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(input)
	stdout := limitedBuffer{limit: 128 << 20}
	stderr := limitedBuffer{limit: 64 << 10}
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pp/%s extension failed: %w: %s", name, err, strconv.QuoteToASCII(strings.TrimSpace(stderr.String())))
	}
	return stdout.Bytes(), nil
}

// Managed directories must not be symlinks or writable by other users.
func privateDir(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("extension directory must not be a symlink")
	}
	return os.Chmod(path, 0700)
}

type limitedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, fmt.Errorf("extension output exceeds size limit")
	}
	return b.Buffer.Write(p)
}
