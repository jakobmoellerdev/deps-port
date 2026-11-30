# Security Policy

## Reporting a Vulnerability

Do not open a public issue for a security vulnerability in deps.

Use GitHub's private vulnerability reporting: the **Security** tab of this repository →
**Report a vulnerability**. Alternatively, follow the Open Component Model
[security policy](https://github.com/open-component-model/.github/blob/main/SECURITY.md).

Please include the affected version (`deps version`), steps to reproduce, the impact you expect,
whether the issue is already public, and a suggested fix if you have one.

## Supported Versions

Only the latest release is supported. Fixes ship in a new release rather than as backports.

## Verifying a Release

Every release file is signed with Sigstore and its provenance is attested to this repository:

```sh
gh attestation verify deps_linux_amd64.tar.xz -R open-component-model/deps
```

Details, including offline verification with the bundles attached to the release:
[Verify a download](docs/install.md#verify-a-download).
