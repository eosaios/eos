#!/usr/bin/env python3
# Copyright (c) 2026 EOSAIOS
# SPDX-License-Identifier: EOS-NCL-1.1
"""Check that third-party notices exist and packaging includes them."""

from __future__ import annotations

import json
from pathlib import Path
import sys
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parent.parent
NOTICE = ROOT / "THIRD_PARTY_NOTICES.md"
LICENSE = ROOT / "LICENSE"
INDEX = ROOT / "licenses" / "index.json"
INSTALLER = ROOT / "installer.iss"
RELEASE = ROOT / ".github" / "workflows" / "release.yml"


def fail(message: str) -> None:
    raise SystemExit(message)


def require_file(path: Path) -> str:
    if not path.is_file() or path.stat().st_size == 0:
        fail(f"missing or empty: {path.relative_to(ROOT)}")
    return path.read_text(encoding="utf-8")


def check_index() -> dict:
    require_file(NOTICE)
    require_file(LICENSE)
    data = json.loads(require_file(INDEX))
    if not data.get("go"):
        fail("licenses/index.json has no Go modules")
    if not data.get("sidecar"):
        fail("licenses/index.json has no sidecar crates")
    notice = NOTICE.read_text(encoding="utf-8")
    if "third_party/eos-core-protocol" not in notice:
        fail("THIRD_PARTY_NOTICES.md must say the protocol snapshot is not a notice")
    for group in ("go", "sidecar"):
        for row in data[group]:
            text_path = ROOT / row["file"]
            if not text_path.is_file() or text_path.stat().st_size == 0:
                fail(f"missing license text: {row['file']}")
            if row["name"] not in notice:
                fail(f"THIRD_PARTY_NOTICES.md does not mention {row['name']}")
    return data


def check_packaging_sources() -> None:
    installer = require_file(INSTALLER)
    release = require_file(RELEASE)
    for needle in ("THIRD_PARTY_NOTICES.md", "LICENSE", "licenses"):
        if needle not in installer:
            fail(f"installer.iss does not package {needle}")
        if needle not in release:
            fail(f"release.yml does not package {needle}")
    if "eos-core-protocol" in installer:
        fail("installer.iss must not treat the protocol snapshot as notices")


def check_archive_layout() -> None:
    sys.path.insert(0, str(ROOT / "scripts"))
    from pack_zip import main as pack_main  # type: ignore

    with tempfile.TemporaryDirectory() as tmp:
        stage = Path(tmp) / "eos-cli_v0.0.0_windows-amd64"
        stage.mkdir()
        (stage / "eos.exe").write_bytes(b"cli")
        (stage / "LICENSE").write_text(LICENSE.read_text(encoding="utf-8"), encoding="utf-8")
        (stage / "THIRD_PARTY_NOTICES.md").write_text(
            NOTICE.read_text(encoding="utf-8"), encoding="utf-8"
        )
        licenses = stage / "licenses"
        licenses.mkdir()
        (licenses / "index.json").write_text(INDEX.read_text(encoding="utf-8"), encoding="utf-8")
        argv = sys.argv
        try:
            sys.argv = ["pack_zip.py", str(stage)]
            if pack_main() != 0:
                fail("pack_zip.py failed")
        finally:
            sys.argv = argv
        archive = Path(str(stage) + ".zip")
        with zipfile.ZipFile(archive) as zipped:
            names = set(zipped.namelist())
        for needed in (
            "LICENSE",
            "THIRD_PARTY_NOTICES.md",
            "licenses/index.json",
        ):
            if needed not in names:
                fail(f"release zip missing {needed}")


def main() -> int:
    check_index()
    check_packaging_sources()
    check_archive_layout()
    print("third-party notices and packaging checks passed")
    return 0


if __name__ == "__main__":
    sys.exit(main())
