package extension

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

func testRelease(t *testing.T, binary []byte) (Manifest, ed25519.PrivateKey, map[string]ed25519.PublicKey) {
	t.Helper()
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(binary)
	return Manifest{KeyID: "test", Protocol: Protocol, Version: "v0.1.0",
			Artifacts: []Artifact{{Name: "yaml", OS: runtime.GOOS, Arch: runtime.GOARCH,
				File: "ged-yaml-" + runtime.GOOS + "-" + runtime.GOARCH, Size: int64(len(binary)), SHA256: hex.EncodeToString(hash[:])}}},
		private, map[string]ed25519.PublicKey{"test": public}
}

func signTest(t *testing.T, m Manifest, private ed25519.PrivateKey) ([]byte, []byte) {
	t.Helper()
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return data, ed25519.Sign(private, data)
}

func TestManifestAuthentication(t *testing.T) {
	m, private, keys := testRelease(t, []byte("executable"))
	data, signature := signTest(t, m, private)
	got, err := verifyManifest(data, signature, keys)
	if err != nil {
		t.Fatal(err)
	}
	if err := got.Artifacts[0].Verify([]byte("executable")); err != nil {
		t.Fatal(err)
	}
	if err := got.Artifacts[0].Verify([]byte("malicious!")); err == nil {
		t.Fatal("accepted changed binary")
	}
	if _, err := VerifyManifest(data, signature); err == nil {
		t.Fatal("production trusts test key")
	}
	for _, tt := range []struct {
		name      string
		data, sig []byte
	}{
		{"changed manifest", append(append([]byte(nil), data...), ' '), signature},
		{"missing signature", data, nil},
		{"short signature", data, signature[:63]},
		{"extra signature", data, append(append([]byte(nil), signature...), 0)},
		{"garbage", []byte("garbage"), signature},
		{"oversized", []byte(strings.Repeat(" ", (64<<10)+1)), signature},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := verifyManifest(tt.data, tt.sig, keys); err == nil {
				t.Fatal("accepted invalid signature/manifest")
			}
		})
	}
}

func TestSignedManifestConstraints(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*Manifest)
	}{
		{"protocol", func(m *Manifest) { m.Protocol++ }},
		{"version traversal", func(m *Manifest) { m.Version = "../v1.0.0" }},
		{"missing version", func(m *Manifest) { m.Version = "" }},
		{"unknown name", func(m *Manifest) { m.Artifacts[0].Name = "arbitrary" }},
		{"wrong filename", func(m *Manifest) { m.Artifacts[0].File = "../evil" }},
		{"wrong os", func(m *Manifest) { m.Artifacts[0].OS = "windows" }},
		{"wrong arch", func(m *Manifest) { m.Artifacts[0].Arch = "unknown" }},
		{"wrong hash", func(m *Manifest) { m.Artifacts[0].SHA256 = "invalid" }},
		{"wrong size", func(m *Manifest) { m.Artifacts[0].Size = 0 }},
		{"oversized binary", func(m *Manifest) { m.Artifacts[0].Size = MaxBinarySize + 1 }},
		{"duplicate artifact", func(m *Manifest) { m.Artifacts = append(m.Artifacts, m.Artifacts[0]) }},
		{"empty artifacts", func(m *Manifest) { m.Artifacts = nil }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, private, keys := testRelease(t, []byte("executable"))
			tt.change(&m)
			data, sig := signTest(t, m, private)
			if _, err := verifyManifest(data, sig, keys); err == nil {
				t.Fatal("accepted invalid signed manifest")
			}
		})
	}
}

func TestEmbeddedKeys(t *testing.T) {
	keys, err := trustedKeys()
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) == 0 {
		t.Fatal("no embedded public keys")
	}
}
