# ServerDNA change log

All notable user-facing changes belong here. Newest entries first.
Move reviewed changes into a dated section only when a release is signed.
Pre-release builds may change their output before the first stable schema.

## 0.1.1-dev

- Add a one-command installer for Ubuntu and Debian with architecture selection and pinned package checksums. The same command upgrades an older installation.
- Add explicit `serverdna update-check` and JSON output. Only this command makes an HTTPS request. No inventory is collected for this request. Nothing is installed automatically.

## 0.1.0-dev

### Added

- Optional live dashboard with two-second refresh, in-memory CPU and RAM graphs, pause, scrolling and disk focus.
- Dedicated disks view with mount labels, filesystem type, total, used, available and reserved capacity.

- Terminal overview and individual identity, hardware, network, services and security commands.
- Linux distribution, kernel, architecture, uptime, boot estimate and virtualization hints.
- CPU sampling, load averages, memory, swap, selected local volumes and capacity bars.
- Local interface addresses, traffic counters, IPv4 routes and TCP listener summaries.
- Compiled service catalogue covering web servers, databases, SSH, containers and security tools.
- Schema 1 JSON and a redacted export command writing only to standard output.
- Width-aware layouts, ASCII meters, optional ANSI styling and NO_COLOR support.
- Static AMD64 and ARM64 builds, script-free Debian archives, manual page and SHA-256 manifests.
- Offline fixtures, fuzz seeds, command tests and disposable distribution checks.

### Safety and privacy

- Fixed input sources, bounded reads and a five-second collection deadline.
- No external programs, network probes, administrative sockets or automatic persistence.
- Strip terminal control characters before formatting. Omit network detail and host-specific fields on export.

### Fixed

- Number the Disks heading in sequence with all visible terminal sections, including when storage data is unavailable.

- Exclude Docker's three injected network configuration file mounts from disk capacity rows.

- Include parent directories before files in Debian archives. A clean Ubuntu installation previously failed when dpkg tried to write the copyright file. Package checks now verify directory order and permissions.

### Known limits

- Process sightings and installed unit files are hints. Stopped and inaccessible services may be indistinguishable.
- Service names, versions, hardware and capture times may still identify a host after redaction.
- Native Linux validation and independent review are required before release. No signed release or APT feed exists.
