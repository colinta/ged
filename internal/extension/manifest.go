// Package extension authenticates official ged extension releases. Trust roots
// are compiled in; neither PATH nor local configuration can add trusted keys.
package extension

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"embed"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"regexp"
	"strings"
)

const Protocol = 1
const MaxBinarySize = 64 << 20

//go:embed keys/*.pem
var keyFiles embed.FS

var versionPattern = regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+$`)

// Manifest is signed as exact JSON bytes, including whitespace. The signature is
// a detached, raw 64-byte Ed25519 signature, not a signature of re-encoded JSON.
type Manifest struct {
	KeyID     string     `json:"key_id"`
	Protocol  int        `json:"protocol"`
	Version   string     `json:"version"`
	Artifacts []Artifact `json:"artifacts"`
}

type Artifact struct {
	Name   string `json:"name"`
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

func Known(name string) bool           { return name == "yaml" || name == "toml" }
func ValidVersion(version string) bool { return versionPattern.MatchString(version) }

func trustedKeys() (map[string]ed25519.PublicKey, error) {
	entries, err := keyFiles.ReadDir("keys")
	if err != nil {
		return nil, err
	}
	keys := make(map[string]ed25519.PublicKey)
	for _, entry := range entries {
		data, err := keyFiles.ReadFile("keys/" + entry.Name())
		if err != nil {
			return nil, err
		}
		block, _ := pem.Decode(data)
		if block == nil || block.Type != "PUBLIC KEY" {
			return nil, fmt.Errorf("invalid embedded public key %s", entry.Name())
		}
		key, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil {
			return nil, err
		}
		pub, ok := key.(ed25519.PublicKey)
		if !ok {
			return nil, fmt.Errorf("embedded key is not Ed25519")
		}
		keys[strings.TrimSuffix(entry.Name(), ".pem")] = pub
	}
	return keys, nil
}

func VerifyManifest(data, signature []byte) (*Manifest, error) {
	keys, err := trustedKeys()
	if err != nil {
		return nil, err
	}
	return verifyManifest(data, signature, keys)
}

func verifyManifest(data, signature []byte, keys map[string]ed25519.PublicKey) (*Manifest, error) {
	if len(data) > 64<<10 || len(signature) != ed25519.SignatureSize {
		return nil, fmt.Errorf("invalid extension manifest or signature size")
	}
	var m Manifest
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&m); err != nil {
		return nil, fmt.Errorf("invalid extension manifest: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("trailing data in extension manifest")
	}
	key, ok := keys[m.KeyID]
	if !ok || !ed25519.Verify(key, data, signature) {
		return nil, fmt.Errorf("extension manifest signature is not trusted")
	}
	if m.Protocol != Protocol || !ValidVersion(m.Version) || len(m.Artifacts) == 0 {
		return nil, fmt.Errorf("unsupported extension protocol or invalid release version/artifacts")
	}
	seen := make(map[string]bool)
	for _, a := range m.Artifacts {
		identity := a.Name + "/" + a.OS + "/" + a.Arch
		hash, err := hex.DecodeString(a.SHA256)
		if !Known(a.Name) || (a.OS != "darwin" && a.OS != "linux") || (a.Arch != "amd64" && a.Arch != "arm64") ||
			a.File != "ged-"+a.Name+"-"+a.OS+"-"+a.Arch || a.Size <= 0 || a.Size > MaxBinarySize ||
			err != nil || len(hash) != sha256.Size || a.SHA256 != strings.ToLower(a.SHA256) || seen[identity] {
			return nil, fmt.Errorf("invalid or duplicate extension artifact %q", identity)
		}
		seen[identity] = true
	}
	return &m, nil
}

func (m *Manifest) Artifact(name, goos, arch string) (*Artifact, error) {
	for _, a := range m.Artifacts {
		if a.Name == name && a.OS == goos && a.Arch == arch {
			return &a, nil
		}
	}
	return nil, fmt.Errorf("extension %s is not available for %s/%s", name, goos, arch)
}

func (a *Artifact) Verify(binary []byte) error {
	hash := sha256.Sum256(binary)
	if int64(len(binary)) != a.Size || hex.EncodeToString(hash[:]) != a.SHA256 {
		return fmt.Errorf("extension %s checksum mismatch", a.Name)
	}
	return nil
}
