<p align="center">
  <img src="doc/serverdna.svg" width="100%" alt="ServerDNA by Nettrede — Know your server. Preview with illustrative data">
</p>

<p align="center">
  <a href="https://github.com/nettrede/ServerDNA/releases/tag/v0.1.1-dev"><b>Download preview</b></a> ·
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

No account, background agent or telemetry. All inventory commands run offline as an ordinary user. Quit the dashboard and it stops sampling.

> [!NOTE]
> **0.1.1-dev · Developer preview.** The banner uses synthetic values. Independent review is pending. This preview is unsigned. The package hashes in the installer check file integrity. They do not establish publisher identity.

## Install on Ubuntu or Debian

Install or upgrade with one command on AMD64 or ARM64. Requires curl and either sudo or a root shell.

```sh
curl -qfsSL https://raw.githubusercontent.com/nettrede/ServerDNA/main/install.sh | sh
```

This runs the [installer from main](install.sh) with your shell's privileges. Read it first. It verifies the package against the SHA-256 pinned in the script, checks the package name, architecture and version, and invokes dpkg. It refuses downgrades. For a fixed version, [download the preview files](https://github.com/nettrede/ServerDNA/releases/tag/v0.1.1-dev).

### Check for updates

```sh
serverdna update-check
serverdna update-check --json
```

Only this command contacts GitHub. It checks the 30 most recent release entries for numeric versions and development tags. Stable builds skip previews. GitHub sees the request IP and a generic user agent. No host inventory, local version, credentials or telemetry are sent. Offline, rate-limited and invalid responses produce an error. Run the installer again to upgrade when ready.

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
