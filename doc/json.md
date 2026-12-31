# JSON schema 1

The standalone disks command emits one section named disks. The five-section overview keeps these rows under hardware. Each Filesystem row precedes its matching capacity row. Live mode is terminal-only.

A successful JSON invocation prints one UTF-8 object and a trailing newline. Diagnostics use stderr. Exit 1 indicates collection timeout or write failure, 2 invalid usage. A successful report may contain unavailable values.

```json
{
  "schema": 1,
  "version": "0.1.0-dev",
  "captured_utc": "2026-12-31T09:00:00Z",
  "redacted": true,
  "sections": [
    {"name": "hardware", "rows": [
      {"label": "RAM", "value": "4.0 GiB used / 16.0 GiB | 12.0 GiB available", "percent": 25}
    ]}
  ]
}
```

Synthetic, abbreviated example. Schema is an integer independent of program version. Timestamp is RFC 3339 UTC at collection start. Section names are identity, hardware, network, services and security. Each rows array is ordered. Labels can repeat. Values are display strings, with Unavailable for missing readings. Optional percent is a number from 0 to 100. Preserve unknown fields when forwarding data and reject unknown schema versions. Do not interpret a missing metric as zero. Avoid parsing human-readable sizes for accounting.

```sh
umask 077
serverdna export > review-locally.json
```

The shell creates or overwrites this file. Choose a fresh name. Remove local reports when no longer needed.
