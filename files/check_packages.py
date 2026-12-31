"""Verify generated development packages without installing or executing them."""
from pathlib import Path
import hashlib, tarfile, io, gzip

root = Path(__file__).resolve().parents[1]
dist = root/"dist"

def members(data):
    assert data.startswith(b"!<arch>\n")
    pos=8
    while pos<len(data):
        head=data[pos:pos+60]
        assert head.endswith(b"`\n")
        size=int(head[48:58])
        pos+=60
        yield head[:16].strip().decode(),data[pos:pos+size]
        pos+=size+size%2
    assert pos==len(data)

def unpack(data):
    files={}
    directories=set()
    with tarfile.open(fileobj=io.BytesIO(data),mode="r:gz") as tar:
        for item in tar:
            if item.isdir():
                assert item.mode==0o755 and item.uid==item.gid==0
                assert item.name.startswith("./usr") and ".." not in item.name
                directories.add(item.name.rstrip("/"))
                continue
            for parent in Path(item.name).parents:
                if parent!=Path("."):
                    assert "./"+parent.as_posix() in directories, item.name
            assert item.isfile() and item.uid==item.gid==0
            assert item.name not in files
            assert item.mode==(0o755 if item.name=="./usr/bin/serverdna" else 0o644)
            files[item.name]=tar.extractfile(item).read()
    return files

if not __debug__:
    raise RuntimeError("Checks require assertions")
lines=(dist/"SHA256SUMS").read_text().splitlines()
assert len(lines)==4
expected=set()
for arch in ("amd64","arm64"):
    binary=dist/("serverdna-linux-"+arch)
    deb=dist/("serverdna_0.1.0~dev_"+arch+".deb")
    for p in (binary,deb):
        expected.add(hashlib.sha256(p.read_bytes()).hexdigest()+"  "+p.name)
    items=list(members(deb.read_bytes()))
    assert [k for k,v in items]==["debian-binary","control.tar.gz","data.tar.gz"]
    assert items[0][1]==b"2.0\n"
    control=unpack(items[1][1])
    assert list(control)==["./control"]
    assert ("Architecture: "+arch+"\n").encode() in control["./control"]
    payload=unpack(items[2][1])
    assert payload.pop("./usr/bin/serverdna")==binary.read_bytes()
    assert payload.pop("./usr/share/doc/serverdna/copyright")==(root/"LICENSE").read_bytes()
    assert gzip.decompress(payload.pop("./usr/share/man/man1/serverdna.1.gz"))==(root/"man/serverdna.1").read_bytes()
    assert gzip.decompress(payload.pop("./usr/share/doc/serverdna/changelog.gz"))==(root/"CHANGELOG.md").read_bytes()
    assert not payload
    print(arch,"package content verified")
assert set(lines)==expected
print("Checksums verified")
