# Installing deps

In CI you don't need to install anything: the composite action downloads, verifies and caches the release binary ([Running deps in CI](ci.md)). Install deps to run it on your machine, in a container image, or in a plain `run:` step.

- [Homebrew (macOS, Linux)](#homebrew)
- [Nix (macOS, Linux)](#nix)
- [Packages](#packages)
- [Static binary](#static-binary)
- [From source](#from-source)
- [Verify a download](#verify-a-download)
- [Local usage](#local-usage)

## Homebrew

On macOS (Apple silicon and Intel) and Linux (amd64, arm64). The deps repository is its own tap (`Formula/deps.rb`):

```sh
brew tap open-component-model/deps https://github.com/open-component-model/deps
brew install open-component-model/deps/deps
```

The formula installs the release binary as `deps` with bash, zsh and fish completions and checks it against the release's sha256. deps keeps it current itself: its `homebrew` manager opens a pull request for each new release, and once it is merged, `brew upgrade deps` picks up the new version. `deps run` needs `git`, which macOS ships with the Command Line Tools.

## Nix

The repository is a flake (`flake.nix`) for `x86_64-linux`, `aarch64-linux`, `x86_64-darwin` and `aarch64-darwin`. Its package installs the release binary with bash, zsh and fish completions; Nix checks it against the hash in the flake.

```sh
nix run github:open-component-model/deps -- version
nix profile install github:open-component-model/deps
```

In a flake, add the input and use `packages.<system>.default`, or `overlays.default` for `pkgs.deps`:

```nix
inputs.deps.url = "github:open-component-model/deps";
inputs.deps.inputs.nixpkgs.follows = "nixpkgs";
```

As with the formula, deps' own `nix` manager moves the flake's download URLs, hashes and version to each new release in one pull request.

## Packages

Every release attaches a Debian, RPM, Arch Linux and Alpine package per architecture as a release asset. Each package installs `/usr/bin/deps` with bash, zsh and fish completions. Download the one for your distribution from the [releases](https://github.com/open-component-model/deps/releases) page and install it locally; the examples use [gh](https://cli.github.com) to fetch the latest release's asset.

**Debian and Ubuntu (amd64, arm64).** The package recommends `git`, which `deps run` needs.

```sh
gh release download --repo open-component-model/deps --pattern "deps_*_$(dpkg --print-architecture).deb"
sudo apt-get install ./deps_*.deb
```

**Fedora and RHEL (x86_64, aarch64).** The packages are unsigned; verify the download with [Sigstore](#verify-a-download) or `checksums.txt` instead.

```sh
gh release download --repo open-component-model/deps --pattern "deps-*.$(uname -m).rpm"
sudo dnf install ./deps-*.rpm
```

**Arch Linux (x86_64, aarch64).** `git` is an optional dependency, needed by `deps run`.

```sh
gh release download --repo open-component-model/deps --pattern "deps-*-$(uname -m).pkg.tar.zst"
sudo pacman -U ./deps-*.pkg.tar.zst
```

**Alpine Linux (x86_64, aarch64).** One package serves every Alpine release, since the binary is static. The package depends on `git`, which `deps run` needs. As root:

```sh
gh release download --repo open-component-model/deps --pattern "deps-*-$(uname -m).apk"
apk add --allow-untrusted ./deps-*.apk
```

`--allow-untrusted` is needed because the release packages carry no apk index signature.

## Static binary

For linux, macOS (`darwin`) and Windows on amd64 and arm64. Each release has one archive per platform on the [releases](https://github.com/open-component-model/deps/releases) page:

- `deps_<linux|darwin>_<arch>.tar.xz` with `deps`, `LICENSE` and the shell completions `completions/deps.bash`, `completions/_deps` (zsh) and `completions/deps.fish`;
- `deps_windows_<arch>.zip` with `deps.exe`, `LICENSE` and `completions/deps.ps1` (PowerShell).

Download it, verify it against `checksums.txt` and extract the binary (replace `vX.Y.Z` with the release):

```sh
base=https://github.com/open-component-model/deps/releases/download/vX.Y.Z
curl -fsSLO "$base/deps_linux_amd64.tar.xz" -O "$base/checksums.txt"
sha256sum -c --ignore-missing checksums.txt && tar -xJf deps_linux_amd64.tar.xz -C ~/.local/bin deps
```

On macOS use `shasum -a 256 -c --ignore-missing` instead of `sha256sum -c --ignore-missing`, or install with [Homebrew](#homebrew). On Windows, compare `Get-FileHash deps_windows_amd64.zip` with its line in `checksums.txt` and extract with `Expand-Archive deps_windows_amd64.zip`. The composite action and the Debian, RPM, Arch Linux and Alpine packages stay Linux-only.

Releases up to v0.6.0 have no archives: they ship the bare binaries `deps_<os>_<arch>` (`.exe` on Windows), verified the same way (`install -m 0755 deps_linux_amd64 ~/.local/bin/deps` after the check).

## From source

`go install github.com/open-component-model/deps/cmd/deps@latest`, or `task build` in a clone, which builds a static `bin/deps`.

## Verify a download

Every release file is attested with [Sigstore](https://www.sigstore.dev) by the release workflow (`.github/workflows/release.yml`): SLSA build provenance for each archive, package, `deps.schema.json` and `checksums.txt`, and an SPDX 2.3 SBOM (syft) of each Linux binary, attested for the archive that ships it (`deps_linux_<arch>.tar.xz`). The packages contain the same binary, so the binary's SBOM describes them too. The bundles are release assets: `<file>.sigstore.json` (provenance), `deps_linux_<arch>.tar.xz.sbom.sigstore.json` and the SBOM itself, `deps_linux_<arch>.tar.xz.spdx.json`. Releases up to v0.6.0 attest the bare binaries instead, so their bundles and SBOMs are named after `deps_linux_<arch>`.

With [gh](https://cli.github.com), against GitHub's attestations API:

```sh
gh attestation verify deps_linux_amd64.tar.xz -R open-component-model/deps
gh attestation verify deps_linux_amd64.tar.xz -R open-component-model/deps --predicate-type https://spdx.dev/Document/v2.3   # the SBOM
```

With the bundle from the release instead of the API (no network call to GitHub's attestations API):

```sh
base=https://github.com/open-component-model/deps/releases/download/vX.Y.Z
curl -fsSLO "$base/deps_linux_amd64.tar.xz" -O "$base/deps_linux_amd64.tar.xz.sigstore.json"
gh attestation verify deps_linux_amd64.tar.xz -R open-component-model/deps --bundle deps_linux_amd64.tar.xz.sigstore.json
```

Fully offline, add `--custom-trusted-root trusted_root.jsonl` from an earlier `gh attestation trusted-root > trusted_root.jsonl`. Or with [cosign](https://github.com/sigstore/cosign) v3:

```sh
cosign verify-blob-attestation --bundle deps_linux_amd64.tar.xz.sigstore.json --type slsaprovenance1 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp '^https://github\.com/open-component-model/deps/\.github/workflows/release\.yml@refs/(tags/vX\.Y\.Z|heads/main)$' \
  deps_linux_amd64.tar.xz
```

The signing identity is the release workflow at the tag (`…/release.yml@refs/tags/<tag>`), or at `refs/heads/main` when a release was republished by hand (`workflow_dispatch`). For the SBOM use `deps_linux_amd64.tar.xz.sbom.sigstore.json` with `--type https://spdx.dev/Document/v2.3`.

**Checksum chain.** `checksums.txt` is attested too, so verifying it covers every file it lists:

```sh
gh attestation verify checksums.txt -R open-component-model/deps && sha256sum -c --ignore-missing checksums.txt
```

## Local usage

```sh
deps plan                  # unified diff on stdout, one line per update or error on stderr
deps plan --show-skipped   # also list skipped deps and why
deps apply                 # write the updates (plus go mod tidy and lockfiles)
deps run --dry-run         # which PRs would be created, updated or closed
deps run                   # push branches and open or update PRs
deps explain 'actions/*'   # rules, candidates and the decision for matching deps
deps schema                # JSON Schema of .deps.yaml
```

```
update  .github/workflows/ci.yml:12  actions/checkout  v6.0.0 -> v7.0.1  (major)
1 updates in 1 files, 0 skipped, 0 errors
```

Exit codes: 0 success, 1 errors, 2 invalid flags or config.

- **Where `run` gets its settings:** the platform comes from the `origin` remote; the token comes from `--token`, `DEPS_TOKEN`, `GITHUB_TOKEN`, `GITEA_TOKEN`, `FORGEJO_TOKEN` or the git credential helper.
- **More:** every flag and environment variable is in the [CLI reference](reference/cli.md).
