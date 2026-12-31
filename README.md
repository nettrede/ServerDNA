<p align="center">
  <img src="doc/serverdna.svg" width="100%" alt="ServerDNA by Nettrede — Know your server. Preview with illustrative data">
</p>

<p align="center">
  <a href="https://github.com/nettrede/ServerDNA/releases/tag/v0.1.0-dev"><b>Download preview</b></a> ·
  <a href="#install-on-ubuntu-or-debian">Install</a> ·
  <a href="doc/architecture.md">How it works</a> ·
  <a href="doc/json.md">JSON</a> ·
  <a href="CHANGELOG.md">Changes</a> ·
  <a href="CONTRIBUTING.md">Contribute</a>
</p>

# ServerDNA

**One SSH session. One command.** Check how full the root filesystem is, see which services are visible and check when the machine last booted. ServerDNA reads local Linux data and prints it in your terminal.

```console
$ serverdna
$ serverdna live
$ serverdna disks
```

No account, background agent or telemetry. Runs offline as an ordinary user. Quit the dashboard and it stops sampling.

> [!NOTE]
> **0.1.0-dev · Developer preview.** The banner uses synthetic values. The Ubuntu 24.04 AMD64 package has been installed and removed in Docker. Native ARM64 testing and independent review are pending. This preview is unsigned. The hashes below check file integrity. They do not establish publisher identity.

## Install on Ubuntu or Debian

[Download the AMD64 package](https://github.com/nettrede/ServerDNA/releases/download/v0.1.0-dev/serverdna-amd64.deb) · [Download the ARM64 package](https://github.com/nettrede/ServerDNA/releases/download/v0.1.0-dev/serverdna-arm64.deb) · [All files and checksums](https://github.com/nettrede/ServerDNA/releases/tag/v0.1.0-dev)

For a test machine with curl and sudo, paste this block. It selects your architecture, verifies the package and asks for elevated privileges only for installation.

```sh
(
  set -eu
  arch=$(dpkg --print-architecture)
  case "$arch" in
    amd64) hash=99529ebf4c877ae2b991b6508144f4f7dbee019d13e024c576464b5a727886e5 ;;
    arm64) hash=7714729d0b016747e8c167b6ba94228c5552de875185525b4316399681c9947c ;;
    *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
  esac
  tmp=$(mktemp -d)
  trap 'rm -f "$tmp/serverdna.deb"; rmdir "$tmp"' EXIT
  cd "$tmp"
  curl -fsSL --proto '=https' --proto-redir '=https' "https://github.com/nettrede/ServerDNA/releases/download/v0.1.0-dev/serverdna-$arch.deb" -o serverdna.deb
  printf '%s  serverdna.deb\n' "$hash" | sha256sum -c -
  sudo dpkg -i ./serverdna.deb
  serverdna --version
)
```

**Remove** with `sudo dpkg -r serverdna`. To update, verify and install a newer package. No automatic updates or APT source are added.

<details>
<summary><b>Run without installing or build from source</b></summary>

Download the matching standalone binary and SHA256SUMS from the same preview. In the download directory, run the following as your own user.

```sh
(
  set -eu
  file="serverdna-linux-$(dpkg --print-architecture)"
  grep -F "  $file" SHA256SUMS | sha256sum -c -
  chmod u+x "$file"
  "./$file" --redact
)
```

To build from a checkout, use a current patched Go toolchain (minimum 1.24). Only Go standard library and local packages are used.

```sh
CGO_ENABLED=0 GOPROXY=off go build -trimpath -o ./serverdna-local ./bin/serverdna
./serverdna-local --redact
```

For Debian builds use Python 3.10+ and run `python3 files/build.py`, then `python3 files/check_packages.py`. See [DEVELOP](DEVELOP) for the test matrix.

</details>

## What do you want to know?

| Question | Command |
| --- | --- |
| Which machine am I on? | `serverdna identity` |
| How busy are the CPU and memory? | `serverdna hardware` |
| Why don't used and available space add up? | `serverdna disks` |
| Which interfaces, routes and TCP listeners are visible? | `serverdna network` |
| Which known services can I see? | `serverdna services` |
| Is a reboot flag present? | `serverdna security` |
| Can I watch a workload for a minute? | `serverdna live` |

The dashboard refreshes every two seconds. **P** pauses, **D** focuses on disks, **J / K** scroll, **R** refreshes and **Q** quits. Use lowercase keys. Recent CPU and RAM history stays in memory for up to 160 samples. Allow at least 36 × 10 cells, or 20 rows for graphs.

**Reading the numbers.** Reserved disk space is free space unavailable to ordinary users. Several mounts can share storage. Inside containers, CPU and memory may reflect the host while services and interfaces reflect the container. A process name alone cannot confirm service health. [See limits and data sources](doc/architecture.md).

## Share a report

```sh
serverdna --redact
serverdna hardware --json
serverdna export
```

`export` writes redacted [schema 1 JSON](doc/json.md) to standard output. Plain `--json` includes private details by default. Review every report before sharing. Versions, hardware and timing can still identify a system. For plain terminal output, use `--no-color` or set `NO_COLOR`.

## Build it with us

Have a distribution we should test or an idea for a clearer disk view? [Open an issue](https://github.com/nettrede/ServerDNA/issues/new/choose) or [fork ServerDNA](https://github.com/nettrede/ServerDNA/fork) and submit a pull request. Include synthetic examples and tests. Nettrede reviews contributions before merging.

[Contributing](CONTRIBUTING.md) · [Manual](man/serverdna.1) · [Roadmap](ROADMAP.md) · [Report a security issue privately](SECURITY.md) · [MIT license](LICENSE)

---

Built in Fredrikstad, Norway by [Nettrede](https://nettrede.no/). **Your server. Your data. Your control.**
