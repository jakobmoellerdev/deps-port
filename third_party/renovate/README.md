# Renovate built-in presets (AGPL-3.0-only)

`presets.json` holds built-in preset definitions of [Renovate](https://github.com/renovatebot/renovate)
(`config:recommended`, `:automergeMinor`, `schedule:weekly`, …). Renovate is © Mend.io, Rhys Arkins
and the Renovate contributors, licensed under the
[GNU Affero General Public License v3.0 only](../../LICENSES/AGPL-3.0-only.txt).
`presets.json` is a covered work under that license and is distributed under AGPL-3.0-only, not
under deps' Apache-2.0 license (see `REUSE.toml`).

## How deps uses it

deps' Renovate compatibility (`deps migrate`, `--renovate`) needs the definitions to translate a
Renovate config that extends built-in presets. deps does **not** compile this file into its
binaries. The release archives and packages ship it as a separate file, aggregated next to the
binary with this README and the AGPL text as `LICENSE`:

- archives: `renovate/presets.json` beside `deps`;
- deb, rpm, Arch, Alpine, Homebrew and Nix: `<prefix>/share/deps/renovate/presets.json`.

deps reads the file at run time, the first time a config extends a built-in preset, from:

1. `$DEPS_RENOVATE_PRESETS`: a local copy of this file, or a URL to one, if set;
2. otherwise the shipped file above;
3. otherwise this file in deps' repository at the release tag or commit the binary was built from
   (`https://raw.githubusercontent.com/open-component-model/deps/<ref>/third_party/renovate/presets.json`).

For 2 and 3, deps accepts only the file it was built with: `internal/renovate/presets_sha256.go`
holds its sha256 (`task presets:sha256` regenerates it).

Configs that extend no built-in preset never read it.

## Source and modifications

Source: `renovatebot/renovate` at commit
[`432153f71f127c9258d0174447a89fb3c3d23d03`](https://github.com/renovatebot/renovate/tree/432153f71f127c9258d0174447a89fb3c3d23d03/lib/config/presets/internal),
files `lib/config/presets/internal/{abandonments,config,default,docker,group,helpers,schedule,security,workarounds}.preset.ts`.
Those TypeScript files are the preferred form for modification. The commit above is their
corresponding source.

Modified on 2026-12-16 by the Open Component Model contributors: the presets listed in
`extract-presets.mjs` were selected and converted from TypeScript objects to JSON, keyed
`<group>:<name>`. The preset contents are otherwise unchanged.

To regenerate the file, run `task presets:update`, which runs `extract-presets.mjs` on a checkout
of the commit above. The script and this README are deps' own (Apache-2.0).
