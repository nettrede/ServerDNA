"""Produce static Linux binaries and script-free Debian packages from source."""
from pathlib import Path
import gzip, hashlib, io, os, subprocess, tarfile, tempfile

ROOT = Path(__file__).resolve().parents[1]
OUT = ROOT / "dist"
VERSION = "0.1.0~dev"

def archive(entries):
    data = io.BytesIO()
    with tarfile.open(fileobj=data, mode="w", format=tarfile.USTAR_FORMAT) as tar:
        directories = set()
        for name, content, mode in entries:
            for parent in reversed(Path(name).parents):
                if parent == Path(".") or parent in directories:
                    continue
                directory = tarfile.TarInfo("./" + parent.as_posix() + "/")
                directory.type = tarfile.DIRTYPE
                directory.mode = 0o755
                tar.addfile(directory)
                directories.add(parent)
            info = tarfile.TarInfo("./" + name)
            info.mode, info.size = mode, len(content)
            tar.addfile(info, io.BytesIO(content))
    return gzip.compress(data.getvalue(), mtime=0)

def deb(arch, binary):
    control = f"""Package: serverdna
Version: {VERSION}
Architecture: {arch}
Section: utils
Priority: optional
Maintainer: Nettrede Olsen <kontakt@nettrede.no>
Homepage: https://nettrede.no/
Description: Read-only local Linux server inventory for the terminal
 Offline terminal and JSON reports with optional identifier redaction.
"""
    payload = archive([
        ("usr/bin/serverdna", binary, 0o755),
        ("usr/share/doc/serverdna/copyright", (ROOT/"LICENSE").read_bytes(), 0o644),
        ("usr/share/doc/serverdna/changelog.gz", gzip.compress((ROOT/"CHANGELOG.md").read_bytes(),mtime=0),0o644),
        ("usr/share/man/man1/serverdna.1.gz", gzip.compress((ROOT/"man/serverdna.1").read_bytes(),mtime=0),0o644),
    ])
    result = bytearray(b"!<arch>\n")
    for name, data in [("debian-binary", b"2.0\n"), ("control.tar.gz", archive([("control", control.encode(), 0o644)])), ("data.tar.gz", payload)]:
        result.extend(f"{name:<16}{0:<12}{0:<6}{0:<6}{'100644':<8}{len(data):<10}`\n".encode())
        result.extend(data)
        if len(data)%2:
            result.extend(b"\n")
    return result

def main():
    OUT.mkdir(exist_ok=True)
    checks = []
    with tempfile.TemporaryDirectory() as temp:
        for arch in ("amd64", "arm64"):
            path = Path(temp)/"serverdna"
            subprocess.run(["go","build","-mod=readonly","-buildvcs=false","-trimpath","-ldflags=-s -w","-o",str(path),"./bin/serverdna"],
                cwd=ROOT,check=True,env=dict(os.environ,GOOS="linux",GOARCH=arch,CGO_ENABLED="0",GOPROXY="off",GOTOOLCHAIN="local"))
            binary=path.read_bytes()
            assert binary[:4]==b"\x7fELF" and int.from_bytes(binary[18:20],"little")=={"amd64":62,"arm64":183}[arch]
            for name, data in [(f"serverdna-linux-{arch}", binary),(f"serverdna_{VERSION}_{arch}.deb",deb(arch,binary))]:
                file=OUT/name
                file.write_bytes(data)
                if os.name=="posix" and name.startswith("serverdna-linux-"):
                    file.chmod(0o755)
                checks.append(f"{hashlib.sha256(data).hexdigest()}  {name}\n")
    (OUT/"SHA256SUMS").write_bytes("".join(checks).encode())

if __name__ == "__main__":
    main()
