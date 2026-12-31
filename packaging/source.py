"""Build a source-only zip with fresh metadata and an explicit list of inputs."""
import re
from pathlib import Path
from zipfile import ZipFile, ZipInfo, ZIP_DEFLATED

ROOT = Path(__file__).resolve().parent.parent
FILES = (ROOT / "packaging/source-files.txt").read_text(encoding="utf-8").splitlines()
if not FILES or FILES != sorted(set(FILES)):
    raise ValueError("Expected a sorted, unique source manifest")

# Match absolute paths at a boundary. A relative staging path such as
# dist/root is unrelated to the home directory of a container user.
home = Path.home()
private_home = None
if home != Path(home.anchor):
    private_home = re.compile(r"(?<![\w./-])" + re.escape(str(home)) + r"(?![\w.-])")

out = ROOT / "dist/MiuStep-source.zip"
out.parent.mkdir(exist_ok=True)
with ZipFile(out.with_suffix(".tmp"), "w") as archive:
    for name in FILES:
        parts = name.split("/")
        if (any(p in ("", ".", "..") for p in parts) or "\\" in name or ":" in name
                or any(p.startswith(".") and p not in {".github", ".gitignore", ".gitattributes", ".editorconfig"}
                       for p in parts)):
            raise ValueError(name)
        src = ROOT / name
        if src.resolve() != src or not src.is_file():
            raise ValueError(name)
        data = src.read_bytes()
        if name.endswith(".png"):
            if not data.startswith(b"\x89PNG") or any(k in data for k in (b"eXIf", b"iTXt", b"tEXt")):
                raise ValueError(name)
        else:
            text = data.decode()
            if (private_home and private_home.search(text)) or "BEGIN " + "PRIVATE KEY" in text:
                raise ValueError(name)
        info = ZipInfo("MiuStep/" + name)
        info.create_system = 3
        info.external_attr = (0o100755 if name.endswith(".sh") else 0o100644) << 16
        archive.writestr(info, data, compress_type=ZIP_DEFLATED)
out.with_suffix(".tmp").replace(out)
print(f"{len(FILES)} source files")
