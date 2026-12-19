"""Build the official Windows distribution from a checkout. Python 3.10+."""
from pathlib import Path
import hashlib
import os
import re
import struct
import subprocess
import zipfile
import time
from urllib.request import urlopen

ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "dist"
BINARY = DIST / "RewardPriceDetector.exe"
PACKAGE = DIST / "RewardPriceDetector-Windows-x64.zip"
VERSION = (ROOT / "VERSION").read_text().strip()
PATTERN = r"(?:0|[1-9][0-9]{0,5})"
if not re.fullmatch(rf"{PATTERN}\.{PATTERN}\.{PATTERN}", VERSION):
    raise ValueError("Revisa VERSION")


def run(*args, windows=False):
    env = os.environ.copy()
    if windows:
        env.update(GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
    subprocess.run(args, cwd=ROOT, check=True, env=env)


def ocr_model():
    model = ROOT / "eng.traineddata"
    expected = "7d4322bd2a7749724879683fc3912cb542f19906c83bcc1a52132556427170b2"
    if model.is_file() and hashlib.sha256(model.read_bytes()).hexdigest() == expected:
        return
    url = "https://raw.githubusercontent.com/tesseract-ocr/tessdata_fast/4.1.0/eng.traineddata"
    for attempt in range(3):
        try:
            with urlopen(url, timeout=60) as response:
                data = response.read(5 * 1024 * 1024)
            break
        except OSError:
            if attempt == 2:
                raise
            time.sleep(3 * (attempt + 1))
    if hashlib.sha256(data).hexdigest() != expected:
        raise ValueError("No coincide la huella del modelo de inglés.")
    model.write_bytes(data)


def resources():
    template = (ROOT / "Ritual.manifest").read_text(encoding="utf-8")
    manifest = DIST / "Ritual.manifest"
    manifest.write_text(template.replace("@VERSION@", VERSION), encoding="utf-8", newline="\n")
    run("go", "run", "github.com/akavel/rsrc@v0.10.2", "-arch", "amd64",
        "-manifest", str(manifest), "-ico", "Ritual.ico", "-o", "ritual_windows_amd64.syso")


def pack():
    pe = BINARY.read_bytes()
    offset, = struct.unpack_from("<I", pe, 60)
    machine, = struct.unpack_from("<H", pe, offset + 4)
    subsystem, = struct.unpack_from("<H", pe, offset + 24 + 68)
    if (pe[:2] != b"MZ" or pe[offset:offset+4] != b"PE\x00\x00" or
            machine != 0x8664 or subsystem != 2 or (ROOT / "firmas.gz").read_bytes() not in pe or
            (ROOT / "eng.traineddata").read_bytes() not in pe):
        raise ValueError("El ejecutable no cumple las comprobaciones de Windows x64.")
    files = {BINARY.name: pe, "VERSION.txt": (VERSION+"\r\n").encode()}
    for name in ("LEEME.txt", "AVISOS.txt"):
        text = (ROOT / name).read_text(encoding="utf-8-sig").replace("@VERSION@", VERSION)
        files[name] = text.replace("\n","\r\n").encode("utf-8-sig")
    with zipfile.ZipFile(PACKAGE, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as out:
        for name, data in files.items():
            info = zipfile.ZipInfo("RewardPriceDetector/" + name, (2026,1,1,0,0,0))
            info.create_system = 0
            info.external_attr = 0x20
            out.writestr(info, data, zipfile.ZIP_DEFLATED, compresslevel=9)
    with zipfile.ZipFile(PACKAGE) as check:
        if check.testzip() or any(check.read("RewardPriceDetector/" + k) != v for k,v in files.items()):
            raise ValueError("ZIP incorrecto")
    checksum = hashlib.sha256(PACKAGE.read_bytes()).hexdigest()
    # The original public download URL still points at the old asset name.
    legacy = DIST / "RitualPriceDetector-Windows-x64.zip"
    legacy.write_bytes(PACKAGE.read_bytes())
    sums = "".join(f"{checksum}  {f.name}\n" for f in (PACKAGE, legacy))
    (DIST / "SHA256SUMS.txt").write_text(sums, encoding="ascii", newline="\n")
    print(VERSION, PACKAGE.name, checksum)


if __name__ == "__main__":
    DIST.mkdir(exist_ok=True)
    ocr_model()
    run("go", "mod", "download")
    run("go", "mod", "verify")
    resources()
    run("go", "vet", "-buildvcs=false", "./...")
    run("go", "test", "-buildvcs=false", "-count=1", "./...")
    run("go", "vet", "-buildvcs=false", "./...", windows=True)
    run("go", "build", "-buildvcs=false", "-trimpath", "-ldflags=-s -w -H=windowsgui",
        "-o", str(BINARY), ".", windows=True)
    pack()
