#!/usr/bin/env python3
# Copyright (c) 2026 EOSAIOS
# SPDX-License-Identifier: EOS-NCL-1.1
"""Generate THIRD_PARTY_NOTICES.md and licenses/ from linked Go modules.

The inventory is the union of modules linked into the EOS CLI for the
release targets. License texts are copied from the module cache. Optional
sidecar crate notices come from a pinned eos-core Cargo.lock.
"""

from __future__ import annotations

import argparse
import io
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import tomllib
import urllib.error
import urllib.request

RELEASE_TARGETS = (
    ("linux", "amd64", "1"),
    ("linux", "arm64", "1"),
    ("darwin", "amd64", "0"),
    ("darwin", "arm64", "0"),
    ("windows", "amd64", "0"),
)
LICENSE_NAME = re.compile(
    r"^(licen[cs]e|copying|notice|unlicense|copyright|patents)([._-].*)?$",
    re.I,
)
SPDX_HINTS = (
    ("Apache License", "Apache-2.0"),
    ("Apache-2.0", "Apache-2.0"),
    ("MIT License", "MIT"),
    ("Permission is hereby granted, free of charge", "MIT"),
    ("Redistribution and use in source and binary forms", "BSD"),
    ("ISC License", "ISC"),
    ("Mozilla Public License", "MPL-2.0"),
    ("GNU GENERAL PUBLIC LICENSE", "GPL"),
    ("SIL OPEN FONT LICENSE", "OFL-1.1"),
    ("This is free and unencumbered software released into the public domain", "Unlicense"),
)
SIDECAR_COMMIT = "a11be267b990d500d8f18ca599fb7640ab2a0b11"
CRATE_URL = "https://static.crates.io/crates/{name}/{name}-{version}.crate"
SPDX_TEXT_URL = "https://raw.githubusercontent.com/spdx/license-list-data/main/text/{spdx}.txt"
SPDX_ALIASES = {
    "MIT/Apache-2.0": "MIT OR Apache-2.0",
    "Apache-2.0/MIT": "Apache-2.0 OR MIT",
    "MIT/Apache-2.0 OR Apache-2.0/MIT": "MIT OR Apache-2.0",
}


def repo_root() -> Path:
    return Path(__file__).resolve().parent.parent


def run_go(args: list[str], env: dict[str, str] | None = None) -> str:
    merged = os.environ.copy()
    merged["GOTOOLCHAIN"] = "local"
    if env:
        merged.update(env)
    proc = subprocess.run(
        ["go", *args],
        cwd=repo_root(),
        env=merged,
        check=False,
        capture_output=True,
        text=True,
    )
    if proc.returncode != 0:
        raise RuntimeError(proc.stderr.strip() or f"go {' '.join(args)} failed")
    return proc.stdout


def linked_go_modules() -> list[tuple[str, str]]:
    found: dict[str, str] = {}
    for goos, goarch, cgo in RELEASE_TARGETS:
        out = run_go(
            ["list", "-deps", "-f", "{{with .Module}}{{.Path}} {{.Version}}{{end}}", "."],
            {"GOOS": goos, "GOARCH": goarch, "CGO_ENABLED": cgo},
        )
        for line in out.splitlines():
            line = line.strip()
            if not line or line.startswith("github.com/eosaios/eos"):
                continue
            path, version = line.split(" ", 1)
            found[path] = version
    return sorted(found.items())


def module_dir(path: str, version: str) -> Path:
    out = run_go(["list", "-m", "-f", "{{.Dir}}", f"{path}@{version}"]).strip()
    if not out:
        raise RuntimeError(f"module directory missing: {path}@{version}")
    return Path(out)


def collect_license_files(root: Path) -> list[Path]:
    files: list[Path] = []
    for dirpath, dirnames, filenames in os.walk(root):
        dirnames[:] = [
            name
            for name in dirnames
            if name not in {".git", "testdata", "vendor", "node_modules"}
        ]
        for name in filenames:
            if LICENSE_NAME.match(name):
                files.append(Path(dirpath) / name)
    files.sort()
    return files


def detect_spdx(texts: list[str]) -> str:
    blob = "\n".join(texts)
    hits: list[str] = []
    for needle, spdx in SPDX_HINTS:
        if needle.lower() in blob.lower() and spdx not in hits:
            hits.append(spdx)
    if not hits:
        return "see license text"
    return " / ".join(hits)


def copyright_line(texts: list[str]) -> str:
    for text in texts:
        for line in text.splitlines():
            stripped = line.strip()
            if stripped.lower().startswith("copyright"):
                return stripped
    return ""


def safe_name(value: str) -> str:
    return re.sub(r"[^A-Za-z0-9._+-]+", "_", value)


def write_license_bundle(dest: Path, title: str, files: list[tuple[str, str]]) -> None:
    dest.parent.mkdir(parents=True, exist_ok=True)
    parts = [title, ""]
    for name, text in files:
        parts.append(f"----- {name} -----")
        parts.append(text.rstrip() + "\n")
    dest.write_text("\n".join(parts), encoding="utf-8")


def read_text(path: Path) -> str:
    data = path.read_bytes()
    for encoding in ("utf-8", "latin-1"):
        try:
            return data.decode(encoding)
        except UnicodeDecodeError:
            continue
    return data.decode("utf-8", errors="replace")


def generate_go(licenses_dir: Path) -> list[dict[str, str]]:
    rows: list[dict[str, str]] = []
    go_dir = licenses_dir / "go"
    if go_dir.exists():
        for old in go_dir.glob("*.txt"):
            old.unlink()
    go_dir.mkdir(parents=True, exist_ok=True)
    for path, version in linked_go_modules():
        root = module_dir(path, version)
        files = collect_license_files(root)
        if not files:
            raise RuntimeError(f"no license file in {path}@{version} ({root})")
        texts = [(str(item.relative_to(root)).replace("\\", "/"), read_text(item)) for item in files]
        rel = f"licenses/go/{safe_name(path)}@{version}.txt"
        write_license_bundle(
            repo_root() / rel,
            f"{path} {version}",
            texts,
        )
        rows.append(
            {
                "name": path,
                "version": version,
                "license": detect_spdx([text for _, text in texts]),
                "copyright": copyright_line([text for _, text in texts]),
                "file": rel,
            }
        )
    return rows


def parse_cargo_lock(path: Path) -> list[tuple[str, str]]:
    crates: list[tuple[str, str]] = []
    name = version = source = None
    for raw in path.read_text(encoding="utf-8").splitlines() + ["[[package]]"]:
        if raw.startswith("[[package]]"):
            if name and version and source and source.startswith("registry+"):
                crates.append((name, version))
            name = version = source = None
            continue
        if raw.startswith("name = "):
            name = raw.split("=", 1)[1].strip().strip('"')
        elif raw.startswith("version = "):
            version = raw.split("=", 1)[1].strip().strip('"')
        elif raw.startswith("source = "):
            source = raw.split("=", 1)[1].strip().strip('"')
    return sorted(set(crates))


def download_crate(name: str, version: str) -> bytes:
    cache = Path("/tmp/eos-crate-cache")
    cache.mkdir(parents=True, exist_ok=True)
    cached = cache / f"{name}-{version}.crate"
    if cached.is_file() and cached.stat().st_size > 0:
        return cached.read_bytes()
    url = CRATE_URL.format(name=name, version=version)
    req = urllib.request.Request(url, headers={"User-Agent": "eos-cli-third-party-notices"})
    last_error: Exception | None = None
    for _ in range(4):
        try:
            with urllib.request.urlopen(req, timeout=60) as resp:
                blob = resp.read()
            cached.write_bytes(blob)
            return blob
        except (urllib.error.HTTPError, urllib.error.URLError, TimeoutError) as err:
            last_error = err
    raise RuntimeError(f"download {name}@{version}: {last_error}")


def crate_members(blob: bytes) -> tuple[list[tuple[str, str]], dict, str]:
    files: list[tuple[str, str]] = []
    cargo: dict = {}
    authors = ""
    with tarfile.open(fileobj=io.BytesIO(blob), mode="r:gz") as archive:
        for member in archive.getmembers():
            if not member.isfile():
                continue
            path = Path(member.name)
            extracted = archive.extractfile(member)
            if extracted is None:
                continue
            data = extracted.read()
            if path.name == "Cargo.toml" and member.name.count("/") == 1:
                cargo = tomllib.loads(data.decode("utf-8"))
            if path.name == "AUTHORS" and member.name.count("/") == 1:
                authors = data.decode("utf-8", errors="replace")
            in_licenses_dir = "LICENSES" in path.parts
            if LICENSE_NAME.match(path.name) or in_licenses_dir:
                files.append((member.name, data.decode("utf-8", errors="replace")))
    files.sort()
    return files, cargo, authors


def spdx_ids(expression: str) -> list[str]:
    cleaned = SPDX_ALIASES.get(expression, expression)
    ids: list[str] = []
    for token in re.split(r"\s+(?:OR|AND)\s+|/", cleaned):
        token = token.replace("WITH LLVM-exception", "").strip()
        if token and token not in ids:
            ids.append(token)
    return ids


def spdx_text(spdx: str) -> str:
    cache = Path("/tmp/eos-spdx-cache")
    cache.mkdir(parents=True, exist_ok=True)
    cached = cache / f"{spdx}.txt"
    if cached.is_file() and cached.stat().st_size > 0:
        return cached.read_text(encoding="utf-8")
    url = SPDX_TEXT_URL.format(spdx=spdx)
    req = urllib.request.Request(url, headers={"User-Agent": "eos-cli-third-party-notices"})
    with urllib.request.urlopen(req, timeout=60) as resp:
        text = resp.read().decode("utf-8")
    cached.write_text(text, encoding="utf-8")
    return text


def crate_license_files(blob: bytes, name: str, version: str) -> list[tuple[str, str]]:
    files, cargo, authors = crate_members(blob)
    if files:
        return files
    package = cargo.get("package", {})
    license_file = package.get("license-file")
    if license_file:
        with tarfile.open(fileobj=io.BytesIO(blob), mode="r:gz") as archive:
            for member in archive.getmembers():
                if member.isfile() and member.name.endswith("/" + license_file):
                    extracted = archive.extractfile(member)
                    if extracted is not None:
                        return [(member.name, extracted.read().decode("utf-8", errors="replace"))]
    expression = package.get("license")
    if not expression:
        return []
    fallback = [
        (
            "NOTICE.txt",
            (
                f"{name} {version} does not ship a license file in the published crate.\n"
                f"Cargo.toml declares: {expression}\n"
                + (f"AUTHORS:\n{authors.strip()}\n" if authors.strip() else "")
            ),
        )
    ]
    for spdx in spdx_ids(expression):
        fallback.append((f"SPDX-{spdx}.txt", spdx_text(spdx)))
    if "LLVM-exception" in expression:
        fallback.append(("SPDX-LLVM-exception.txt", spdx_text("LLVM-exception")))
    return fallback


def generate_sidecar(licenses_dir: Path, cargo_lock: Path) -> list[dict[str, str]]:
    rows: list[dict[str, str]] = []
    side_dir = licenses_dir / "sidecar"
    if side_dir.exists():
        for old in side_dir.glob("*.txt"):
            old.unlink()
    side_dir.mkdir(parents=True, exist_ok=True)
    crates = parse_cargo_lock(cargo_lock)
    missing: list[str] = []
    for name, version in crates:
        files = crate_license_files(download_crate(name, version), name, version)
        if not files:
            missing.append(f"{name}@{version}")
            continue
        rel = f"licenses/sidecar/{safe_name(name)}-{version}.txt"
        write_license_bundle(repo_root() / rel, f"{name} {version}", files)
        rows.append(
            {
                "name": name,
                "version": version,
                "license": detect_spdx([text for _, text in files]),
                "copyright": copyright_line([text for _, text in files]),
                "file": rel,
            }
        )
        print(f"sidecar {name}@{version}", flush=True)
    if missing:
        raise RuntimeError("crates missing license files: " + ", ".join(missing))
    return rows


def markdown_table(rows: list[dict[str, str]]) -> str:
    lines = [
        "| Name | Version | License | Copyright | Text |",
        "|---|---|---|---|---|",
    ]
    for row in rows:
        copyright = row["copyright"].replace("|", "\\|") or "see license text"
        lines.append(
            f"| `{row['name']}` | `{row['version']}` | {row['license']} | {copyright} | [{row['file']}]({row['file']}) |"
        )
    return "\n".join(lines)


def write_notices(go_rows: list[dict[str, str]], sidecar_rows: list[dict[str, str]]) -> None:
    body = f"""# Third-party notices

EOS CLI is distributed under the EOS Non-Commercial License v1.1 in `LICENSE`.
This file lists third-party software that is actually shipped with the CLI
binary and the vendored EOS Core sidecar.

`third_party/eos-core-protocol/` is an internal protocol snapshot. It is not a
third-party notice.

Regenerate with:

```
python3 scripts/generate_third_party_notices.py --cargo-lock <eos-core Cargo.lock>
```

## Go modules linked into the CLI

These modules are the union of packages linked into `eos` / `eos.exe` for the
release targets linux/amd64, linux/arm64, darwin/amd64, darwin/arm64 and
windows/amd64. Direct `go.mod` requirements that are not imported by the CLI
binary are omitted.

{markdown_table(go_rows)}

## EOS Core sidecar

Release archives and the Windows installer ship a signed `eos-core` sidecar
built from `eosaios/eos-core-rs` commit `{SIDECAR_COMMIT}`. The sidecar itself
is EOS software under `LICENSE`. The crates below are the crates.io packages
recorded in that commit's `Cargo.lock`. Workspace path crates owned by EOS are
omitted.

{markdown_table(sidecar_rows) if sidecar_rows else "_Sidecar crate texts were not generated in this run._"}

## Model catalog

Release archives also include `MODEL-CATALOG-LICENSE.txt` for the bundled model
catalog metadata.
"""
    (repo_root() / "THIRD_PARTY_NOTICES.md").write_text(body, encoding="utf-8")
    index = {"go": go_rows, "sidecar": sidecar_rows, "sidecar_commit": SIDECAR_COMMIT}
    (repo_root() / "licenses" / "index.json").write_text(
        json.dumps(index, indent=2, ensure_ascii=False) + "\n",
        encoding="utf-8",
    )


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--cargo-lock", type=Path, help="eos-core Cargo.lock for sidecar crates")
    parser.add_argument("--skip-sidecar", action="store_true")
    args = parser.parse_args()
    licenses_dir = repo_root() / "licenses"
    licenses_dir.mkdir(exist_ok=True)
    go_rows = generate_go(licenses_dir)
    sidecar_rows: list[dict[str, str]] = []
    if not args.skip_sidecar:
        if args.cargo_lock is None:
            print("error: --cargo-lock is required unless --skip-sidecar", file=sys.stderr)
            return 2
        sidecar_rows = generate_sidecar(licenses_dir, args.cargo_lock)
    write_notices(go_rows, sidecar_rows)
    print(f"wrote {len(go_rows)} Go modules and {len(sidecar_rows)} sidecar crates")
    return 0


if __name__ == "__main__":
    sys.exit(main())
