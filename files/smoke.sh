#!/bin/sh
# Only run in a disposable container, without production mounts.
set -eu
test "$(id -u)" -ne 0
test ! -w /etc
test ! -w /usr/bin
test ! -w /tmp
serverdna --version | grep -F '0.1.0-dev'
serverdna --help | grep -F 'Know your server'
for section in identity hardware services security network; do
  serverdna "$section" --json | grep -F "\"name\": \"$section\""
done
serverdna --no-color | grep -F 'ServerDNA'
serverdna export | python3 -c '
import json,sys
r=json.load(sys.stdin)
assert r["schema"]==1 and r["redacted"] and len(r["sections"])==5
rows={row["label"]:row["value"] for s in r["sections"] for row in s["rows"]}
assert not set(rows).intersection({"Hostname","Model","Boot (UTC)","IPv4 route","TCP listen","TCP6 listen","Time zone","Manufacturer"})
assert rows["Kernel"]!="Unavailable" and rows["RAM"]!="Unavailable"
'
rc=0
serverdna unsupported >/dev/null 2>&1 || rc=$?
test "$rc" -eq 2
