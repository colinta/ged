package extension

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Exercise exactly the raw Ed25519 signature format used by the release job.
// All key material here is ephemeral; the production private key is never read.
func TestOpenSSLSignatureCompatibility(t *testing.T) {
	openssl, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("openssl not installed")
	}
	m, private, keys := testRelease(t, []byte("executable"))
	data, goSignature := signTest(t, m, private)
	dir := t.TempDir()
	keyDER, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	publicDER, err := x509.MarshalPKIXPublicKey(private.Public().(ed25519.PublicKey))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{
		"private.pem":   pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}),
		"public.pem":    pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicDER}),
		"manifest.json": data, "go.sig": goSignature,
	}
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"pkeyutl", "-sign", "-rawin", "-inkey", "private.pem", "-in", "manifest.json", "-out", "openssl.sig"},
		{"pkeyutl", "-verify", "-rawin", "-pubin", "-inkey", "public.pem", "-in", "manifest.json", "-sigfile", "go.sig"},
	} {
		cmd := exec.Command(openssl, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("OpenSSL: %v %s", err, out)
		}
	}
	signature, err := os.ReadFile(filepath.Join(dir, "openssl.sig"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := verifyManifest(data, signature, keys); err != nil {
		t.Fatal(err)
	}
}
