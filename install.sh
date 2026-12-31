#!/bin/sh
# ServerDNA developer preview. Inspect this file before running it.
set -eu

install_serverdna() (
    version=0.1.1-dev
    deb_version=0.1.1~dev
    for tool in dpkg dpkg-query dpkg-deb curl sha256sum mktemp; do
        command -v "$tool" >/dev/null || { echo "Missing requirement: $tool" >&2; exit 1; }
    done
    arch=$(dpkg --print-architecture)
    case "$arch" in
        amd64) hash=6864c683c0b784de8c3463c9cbc2dbf008ee7d3a5e1c9c4cad3e2f5a3653fceb ;;
        arm64) hash=b97e21a2c89777e70ea998af9964609603b24a12c0d5a7739f4019333b933527 ;;
        *) echo "Unsupported architecture: $arch" >&2; exit 1 ;;
    esac
    current=$(dpkg-query -W -f='${Version}' serverdna 2>/dev/null || true)
    if [ -n "$current" ] && dpkg --compare-versions "$current" gt "$deb_version"; then
        echo "Keeping newer package $current."
        exit 0
    fi
    if [ "$(id -u)" -ne 0 ] && ! command -v sudo >/dev/null; then
        echo "Install with sudo or run as root." >&2
        exit 1
    fi
    umask 077
    tmp=$(mktemp -d /tmp/serverdna.XXXXXXXX)
    trap 'rm -f "$tmp/serverdna.deb"; rmdir "$tmp"' EXIT
    cd "$tmp"
    echo "Downloading ServerDNA $version for $arch..."
    curl -q -fsSL --proto '=https' --proto-redir '=https' --max-time 90 --max-filesize 16777216 "https://github.com/nettrede/ServerDNA/releases/download/v$version/serverdna-$arch.deb" -o serverdna.deb
    printf '%s  serverdna.deb\n' "$hash" | sha256sum -c -
    test "$(dpkg-deb -f serverdna.deb Package)" = serverdna
    test "$(dpkg-deb -f serverdna.deb Version)" = "$deb_version"
    test "$(dpkg-deb -f serverdna.deb Architecture)" = "$arch"
    if [ "$(id -u)" -eq 0 ]; then
        dpkg -i "$tmp/serverdna.deb"
    else
        sudo dpkg -i "$tmp/serverdna.deb"
    fi
    /usr/bin/serverdna --version
    echo 'Ready. Try serverdna live or serverdna update-check.'
)

install_serverdna
