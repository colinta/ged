# Signed ged extensions

JSON is built into ged. YAML and TOML are separate Go modules and official
release executables; neither parser is linked into the core binary. The core
test fixture reader still uses yaml.v3 as a test-only dependency.

## Installation

After the first extension release has been published:

```sh
ged extension install yaml v0.1.0
ged extension install toml v0.1.0

ged yaml/4 < config.yaml
ged pp/yaml/4/safe < config.yaml
ged pp/toml < config.toml
```

Installation requires an explicit version and downloads only from
`github.com/colinta/ged/releases/download/extensions-<version>/`.
There is no automatic installation, PATH search, custom URL, local executable,
or local trust-key override.

Storage is under `os.UserConfigDir()/ged/extensions`:
`~/Library/Application Support/ged/extensions` on macOS and normally
`~/.config/ged/extensions` on Linux.

Reinstalling the same version repairs a damaged bundle. Old versions remain on
disk; installing a previously published version is an explicit downgrade.
Manifests are not time-limited. Offline clients cannot learn about key
revocation; removing a compromised trust root requires a core update.

## Formatting options

- YAML: 2 spaces by default; one width from 2 to 1024. Tabs and compact mode
  are not supported. `safe` may precede or follow the indentation width.
- YAML `safe`: permits arrays, objects with unique string keys, strings,
  booleans, finite numbers, and null. Rejects anchors/aliases, merge keys,
  timestamps, binary data, sets, non-finite numbers, custom tags, and
  serialization-specific types. Explicit tags for permitted basic types are
  allowed. Quoting a timestamp makes it an ordinary string.
- TOML: no options. Normalizes horizontal whitespace and uses 2 spaces for
  multiline array indentation, preserving keys, values, comments, and line
  breaks.

YAML formatting preserves comments, ordering, anchors, and scalar styles, but
can normalize syntax beyond whitespace. Its `safe` option is a data-subset
validator, not a sandbox or a resource-usage guarantee.

## Trust and execution

`internal/extension/keys/*.pem` contains only public Ed25519 keys. The
filename without `.pem` is the key ID. The release private key must never
enter this repository.

A release contains:

- `manifest.json`: key ID, protocol version, release version, and each
  extension/platform artifact's name, filename, byte length, and SHA-256.
- `manifest.sig`: a raw 64-byte Ed25519 signature of the **exact manifest
  bytes**, including whitespace.
- Eight executable files: YAML and TOML for darwin/linux, amd64/arm64.

The installer verifies the signature before downloading a binary, and verifies
that binary against the signed size and hash. Every invocation re-verifies the
installed signature, extension identity, platform, protocol, and binary.
Neither an executable filename nor a locally supplied public key grants trust.

Execution uses a newly created private directory inside the extension store and
a copy of the verified bytes, rather than executing the installed pathname after
hashing it. It does not depend on executable permissions on the system temp
filesystem. The configuration/store path and its ancestors must be controlled
by the user. This
avoids executing a changed installation file. No shell is involved. The child
gets only `GED_EXTENSION_PROTOCOL=1`, not the parent's credentials or PATH.
It has a 2-minute deadline, 128 MiB stdout limit, and 64 KiB stderr limit.
Stdout is discarded on failure.

These are **trusted native executables**, not sandboxed programs. They run with
the user's OS privileges. Protection does not extend to a hostile process
already running as the same user, which could modify ged itself or its private
execution directory. Ed25519 signatures also do not replace Apple Developer ID
signing/notarization or enterprise executable policies. A managed Mac may refuse
to run these binaries until its normal code-signing requirements are met.

## Development

Each extension is an independent module:

```sh
(cd extensions/ged-yaml && go test ./... && go vet ./...)
(cd extensions/ged-toml && go test ./... && go vet ./...)
```

They can be run directly from source for development:

```sh
(cd extensions/ged-yaml && go run . 4 safe < /path/to/config.yaml)
(cd extensions/ged-toml && go run . < /path/to/config.toml)
```

Core ged deliberately will **not** load a development executable, even if
named `ged-yaml`. Security tests use ephemeral keys inside the test process;
there is no production trust bypass.

## First-time maintainer setup

The initial setup created:

- A private Ed25519 key at
  `~/.config/ged-signing/extension-release-2026.pem` (directory 700, file 600).
- Its public half at `internal/extension/keys/release-2026.pem`.
- GitHub environment `extension-signing`, restricted to the `main` branch,
  with approval required from colinta and admin bypass disabled.
- Environment secret `GED_EXTENSION_SIGNING_KEY`, containing the private PEM.

**Back up the private PEM as a secure attachment in a password manager.**
GitHub cannot return a secret's value later. The local file is unencrypted;
its filesystem permissions are the only at-rest protection there. Do not paste
it into an issue, terminal transcript, or chat. After confirming the secure
backup, the local copy can be removed if desired.

The approver may approve their own workflow run, so a sole maintainer can
release. Approval is still a separate, explicit step. Review the workflow
commit and artifacts before approving: code in a signing step can steal the
key. No cryptographic mechanism protects against a malicious signing workflow
that you approve.

## Publishing

After reviewing, committing, and pushing the implementation to main:

```sh
gh workflow run extension-release.yml --ref main -f version=v0.1.0
gh run list --workflow extension-release.yml
```

Open the run in GitHub and approve the `extension-signing` deployment after
the build/test job succeeds. The signing job has no checkout or Go toolchain
and never executes downloaded artifacts. It constructs the manifest from the
downloaded binaries, signs it, and uploads the signed bundle. A separate job
with repository write permission publishes `extensions-v0.1.0`; the signing
job has only read permission and pinned actions. A Linux/amd64 smoke-test job
executes the actual built artifacts before approval. All four platform binaries
per extension are built, but macOS binaries are not execution-tested in CI
because runner availability was blocking releases. The sign and publish
jobs verify the signature against the workflow's public key; publishing also
rechecks artifact hashes. Extension releases do not replace the repository's
latest core release. Tags/assets are not inherently immutable on GitHub; a
repository writer may replace them unless immutable releases are enabled, but
replacement executables must still match a publisher-signed manifest.

Review the required environment protection at:
https://github.com/colinta/ged/settings/environments

Normal core release builds must include the embedded public key and extension
client before users can install extensions.

## Key rotation

Generate a new Ed25519 private key outside the checkout with `umask 077`.
Add its public PEM under a new key ID in `internal/extension/keys/`, ship a
core release trusting both keys, then switch the workflow's `key_id` and
environment secret (also update the workflow's public-key PEM). Keep the
old public key while old extension releases must
remain installable. In a compromise, remove the old public key and release
updated core binaries; old offline binaries will still trust the old key.
