from pathlib import Path
import sys

root = Path(__file__).resolve().parents[1]
blocked = []
for directory in ("cmd", "internal", "ui", "assets", "licenses"):
    for path in (root / directory).rglob("*"):
        if not path.is_file():
            continue
        if path.suffix.lower() in {".exe", ".dll", ".zip", ".tar", ".gz"} or path.name in {"scrcpy-server", "adb", "scrcpy"}:
            blocked.append(str(path.relative_to(root)))
if blocked:
    print("External runtime files must not be redistributed:", *blocked, sep="\n")
    sys.exit(1)
print("Distribution check passed: no scrcpy, ADB, server, DLL or runtime archive in source assets.")
