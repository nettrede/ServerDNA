#!/bin/sh
set -eu
# Observe only the inventory process inside a disposable container.
trace=$(strace -f -qq -e trace=execve,execveat,openat,creat,connect,bind,listen,socket,unlink,rename,chmod,mkdir,setsid /usr/bin/serverdna 2>&1 >/dev/null)
test "$(printf '%s\n' "$trace" | grep -c 'execve(')" -eq 1
if printf '%s\n' "$trace" | grep -E 'O_WRONLY|O_RDWR|O_CREAT|O_TRUNC|creat\(|execveat\(|connect\(|listen\(|socket\(AF_INET|unlink\(|rename\(|chmod\(|mkdir\(|setsid\(|/environ|/cmdline|/shadow|/\.ssh/'; then
  echo "Unexpected system call" >&2
  exit 1
fi
