#!/usr/bin/env python3
"""Collect available license notices for the exact local build. Not a legal audit."""
import json
import pathlib
import subprocess
import sys
import urllib.parse

root = pathlib.Path(__file__).resolve().parent.parent
output = root / "THIRD_PARTY_NOTICES.txt"
cache = pathlib.Path(subprocess.check_output(["go", "env", "GOMODCACHE"], text=True).strip())
goroot = pathlib.Path(subprocess.check_output(["go", "env", "GOROOT"], text=True).strip())
parts = [
    "SPLITIX — THIRD-PARTY NOTICES",
    "Generated from the locally built executables and npm lockfile/installed packages.",
    "This inventory records available notices; it is not an exhaustive rights audit.",
    "Original Byp license: LICENSE. Upstream: https://github.com/devlsam/Byp/tree/157df5b",
    "sing-box is installed separately by the system package manager, not bundled.",
]
missing = []
def is_notice(p):
    return p.is_file() and p.name.lower().startswith(("license", "licence", "copying", "notice", "copyright", "unlicense", "ofl"))

def append_notices(label, directory, source):
    parts.extend(["", "=" * 78, label, "Source: " + source])
    files = sorted((p for p in directory.iterdir() if is_notice(p)), key=lambda p:p.name) if directory.is_dir() else []
    if not files:
        parts.append("No root license text found in the local package.")
        missing.append(label)
        return
    for p in files:
        parts.extend(["", "--- " + p.name + " ---", p.read_text(encoding="utf-8", errors="replace")])

def escape_go(s):
    return "".join("!" + c.lower() if c.isupper() else c for c in s)

modules = set()
toolchains = set()
for binary in ("splitix", "splitix-net-helper"):
    meta = subprocess.check_output(["go", "version", "-m", str(root / "bin" / binary)], text=True)
    toolchains.add(meta.splitlines()[0].split(": ", 1)[-1])
    for line in meta.splitlines():
        fields = line.split()
        if len(fields) >= 3 and fields[0] == "dep":
            modules.add((fields[1], fields[2]))

parts.append("Go build toolchain(s): " + ", ".join(sorted(toolchains)))
go_license_dir = goroot if (goroot / "LICENSE").is_file() else pathlib.Path("/usr/share/licenses/go")
append_notices("Go standard library / toolchain", go_license_dir, "https://go.dev/src/")
for module, version in sorted(modules):
    directory = cache / (escape_go(module) + "@" + escape_go(version))
    append_notices(module + " " + version, directory, "https://pkg.go.dev/" + module + "@" + version)

lock = json.loads((root / "frontend/package-lock.json").read_text())
for path, pkg in sorted(lock["packages"].items()):
    if not path:
        continue
    label = path + " " + str(pkg.get("version", "?")) + " — " + str(pkg.get("license", "unspecified"))
    directory = root / "frontend" / path
    url = pkg.get("resolved", "https://www.npmjs.com/")
    if directory.is_dir():
        # These split packages share the corresponding project's root license.
        name = path.split("node_modules/")[-1]
        if name.startswith("@rolldown/binding-"):
            parent = root / "frontend/node_modules/rolldown"
            parent_meta = json.loads((parent / "package.json").read_text()) if (parent / "package.json").is_file() else {}
            if parent_meta.get("version") == pkg.get("version") and (parent / "LICENSE").is_file():
                directory = parent
                url += " (matching rolldown project license)"
        if name == "@wailsio/runtime":
            wails = [(m,v) for m,v in modules if m == "github.com/wailsapp/wails/v3" and v.lstrip("v") == pkg.get("version")]
            if wails:
                m,v = wails[0]
                candidate = cache / (escape_go(m) + "@" + escape_go(v))
                if (candidate / "LICENSE").is_file():
                    directory = candidate
                    url += " (same-version Wails project license)"
        append_notices(label, directory, url)
    else:
        parts.extend(["", "=" * 78, label, "Source: " + url, "Not installed on this build host (e.g. optional platform package)."])

inter = root / "frontend/Inter Font License.txt"
parts.extend(["", "=" * 78, "Inherited Inter font notice", inter.read_text(encoding="utf-8", errors="replace")])
parts.extend(["", "=" * 78, "NOTICE COLLECTION LIMITATIONS", "Root license text not located for:", *missing, "Review inherited assets and any missing notices before public distribution."])
output.write_text("\n".join(parts) + "\n", encoding="utf-8")
print(f"Collected {len(modules)} linked Go modules, {len(lock['packages'])-1} npm lockfile entries; {len(missing)} installed packages without root notice text.")
for label in missing:
    print("NOTICE REVIEW:", label)
