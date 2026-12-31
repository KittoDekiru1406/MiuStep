"""Check an exported source tree, including links and release metadata."""
import argparse
import re
import subprocess
from pathlib import Path
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]


def check(condition, message):
    if not condition:
        raise SystemExit(message)


def headings(text):
    for title in re.findall(r"^#+ (.+)$", text, re.MULTILINE):
        yield re.sub(r"[^\w -]", "", title.lower()).replace(" ", "-")


def verify(public):
    files = (ROOT / "packaging/source-files.txt").read_text(encoding="utf-8").splitlines()
    check(files == sorted(set(files)), "Sort the manifest and remove duplicates")
    if public:
        raw = subprocess.check_output(["git", "ls-files", "-z"], cwd=ROOT)
        tracked = set(raw.decode().split("\0")[:-1])
        diff = sorted(tracked.symmetric_difference(files))
        check(not diff, f"Public Git index differs from manifest: {diff}")

    documents = {}
    with ZipFile(ROOT / "dist/MiuStep-source.zip") as archive:
        check(archive.namelist() == ["MiuStep/" + path for path in files], "Unexpected ZIP contents")
        for path, entry in zip(files, archive.infolist()):
            mode = 0o100755 if path.endswith(".sh") else 0o100644
            check(entry.external_attr >> 16 == mode and not entry.extra, f"Unexpected metadata: {path}")
            data = archive.read(entry)
            check(data == (ROOT / path).read_bytes(), f"Rebuild the source archive: {path}")
            if not path.endswith(".png"):
                documents[path] = data.decode("utf-8")

    version = re.search(r"^MiuStep (\d+\.\d+\.\d+) preview$", documents["NOTICE"], re.MULTILINE)
    check(version, "Expected a preview version in NOTICE")
    v = version.group(1)
    for path, marker in {
        "internal/update/manifest.go": f'const Version = "{v}"',
        "build-mac.sh": f"<key>CFBundleShortVersionString</key><string>{v}</string>",
        "packaging/linux.sh": f"Version: {v}\n",
        "packaging/windows.nsi": f'"DisplayVersion" "{v}"',
        "internal/ui/index.html": f"MiuStep {v} · Preview",
        "internal/ui/vi.json": f"MiuStep {v} · Preview",
        "CHANGELOG.md": f"## {v}\n",
        "README.md": f"**{v} ·",
        "README.vi.md": f"· {v} preview",
        "docs/release.md": f"## {v} preview",
    }.items():
        check(marker in documents[path], f"Check release version in {path}")

    links = 0
    for path, text in documents.items():
        if not path.endswith(".md"):
            continue
        for link in re.findall(r"\]\(([^)]+)\)", text):
            if link.startswith(("https://", "http://")):
                continue
            filename, _, anchor = link.partition("#")
            target = path
            if filename:
                target = ((ROOT / path).parent / filename).resolve().relative_to(ROOT).as_posix()
            check(target in files, f"Missing link in {path}: {link}")
            if anchor:
                check(anchor in headings(documents[target]), f"Missing heading in {path}: {link}")
            links += 1
    print(f"{v} verified: {len(files)} source files and {links} local links")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--public", action="store_true", help="Require an exact public Git index")
    verify(parser.parse_args().public)
