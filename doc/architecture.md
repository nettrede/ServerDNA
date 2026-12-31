# Architecture and limits

The CLI selects one or all collectors. Collectors produce ordered rows. Normalization strips control sequences and bounds field length before either renderer runs. The CLI times out after five seconds of collection. Output blocking and uninterruptible kernel I/O are outside that guarantee.

| Module | Local inputs | Interpretation |
| --- | --- | --- |
| Identity | os-release, proc kernel hostname and release, uptime, local clock, DMI vendor and product, systemd container hint | Boot estimated from wall time. No physical-host assumption when classification fails. |
| Hardware | proc cpuinfo, stat, loadavg and meminfo, self/mounts, statfs | Two CPU samples about 150 ms apart. Idle includes I/O wait. Available memory includes reclaimable memory. Reserved disk blocks explain why used and available need not sum to capacity. |
| Network | Go interface enumeration via local kernel netlink, sysfs byte counters, proc net route, tcp and tcp6 | Addresses include IPv6. Routes are IPv4 only. Byte counters are cumulative. Only TCP LISTEN records are displayed. No packet is sent to a remote host. |
| Services | Selected systemd unit filenames and numeric proc PID comm names | A visible matching process is a hint. Names can be spoofed. A missing unit does not rule out a different supervisor, container or custom installation. |
| Security | Selected service hints, listener tables and reboot-required marker | No firewall rule inspection, package refresh, exposure test or security score. |

## Bounds and failure behavior

- Up to 1 MiB per file. Oversized or inaccessible data is treated as missing. Up to 4096 proc directory entries per service pass. Process names are compared locally, never listed.
- Up to 24 selected local-type mounts including root overlay, 32 interfaces, 12 addresses per interface, 32 IPv4 routes and 64 unique ports per TCP family. Kernel interface enumeration itself may return more entries.
- Container namespaces and permission restrictions affect results. CPU counts and memory may reflect the host rather than a container quota. Local filesystem types cannot prove that backing storage is physically local.
- The trust boundary is the local OS. Run as an ordinary user on a trusted host with genuine procfs and sysfs. Never point this program at an untrusted filesystem image. Files can change during sampling. The report is not an atomic capture.
- No shell, external programs, service manager, plugin loader, privileged socket, credential store or remote service is needed.

## Redaction

Host name, boot timestamp, time zone, DMI names, non-root mount names, interfaces, addresses, routes, traffic and listeners are omitted. OS, kernel, uptime, capture time, hardware measurements and service hints remain. A combination of these values can identify a server. Redaction is not anonymization. Review reports and screenshots manually.
