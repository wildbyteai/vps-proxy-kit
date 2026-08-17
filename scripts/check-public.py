#!/usr/bin/env python3
from __future__ import annotations

import re
import sys
from pathlib import Path


TEXT_SUFFIXES = {
    "", ".go", ".md", ".json", ".yaml", ".yml", ".txt", ".example",
    ".service", ".py", ".sh", ".mod", ".sum",
}

FORBIDDEN = {
    "private key material": re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----"),
    "GitHub token": re.compile(r"\bgh[pousr]_[A-Za-z0-9]{20,}\b"),
    "OpenAI-style secret": re.compile(r"\bsk-[A-Za-z0-9_-]{20,}\b"),
    "macOS home path": re.compile(r"/Users/[^/\s]+/"),
    "Linux home path": re.compile(r"/home/[^/\s]+/"),
    "BYTEWATCHER private workspace": re.compile(r"BYTEWATCHER|上海传美", re.IGNORECASE),
}


def main() -> int:
    root = Path(sys.argv[1] if len(sys.argv) > 1 else ".").resolve()
    scanner = Path(__file__).resolve()
    findings: list[str] = []
    for path in sorted(root.rglob("*")):
        if not path.is_file() or ".git" in path.parts:
            continue
        # The scanner necessarily contains the signatures it searches for.
        if path.resolve() == scanner:
            continue
        if path.suffix not in TEXT_SUFFIXES and path.name not in {"Makefile", "LICENSE"}:
            continue
        try:
            text = path.read_text(encoding="utf-8")
        except UnicodeDecodeError:
            continue
        for label, pattern in FORBIDDEN.items():
            match = pattern.search(text)
            if match:
                line = text.count("\n", 0, match.start()) + 1
                findings.append(f"{path.relative_to(root)}:{line}: {label}")

    if findings:
        print("public scan failed:", file=sys.stderr)
        for finding in findings:
            print(f"  {finding}", file=sys.stderr)
        return 1
    print(f"public scan passed: {root}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
