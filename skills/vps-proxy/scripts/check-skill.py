#!/usr/bin/env python3
from __future__ import annotations

import re
import sys
from pathlib import Path


def main() -> int:
    root = Path(sys.argv[1] if len(sys.argv) > 1 else Path(__file__).resolve().parents[1])
    skill = root / "SKILL.md"
    if not skill.is_file():
        print(f"missing {skill}", file=sys.stderr)
        return 1

    text = skill.read_text(encoding="utf-8")
    errors: list[str] = []
    if "TODO" in text:
        errors.append("SKILL.md still contains TODO")
    if not text.startswith("---\n"):
        errors.append("SKILL.md is missing YAML frontmatter")
    if not re.search(r"(?m)^name: vps-proxy$", text):
        errors.append("frontmatter name must be vps-proxy")
    description = re.search(r"(?m)^description: (.+)$", text)
    if not description or len(description.group(1).strip()) < 40:
        errors.append("description is missing or too short")

    for target in re.findall(r"\[[^]]+\]\(([^)]+\.md)\)", text):
        if not (root / target).is_file():
            errors.append(f"missing referenced file: {target}")

    for required in [
        "agents/openai.yaml",
        "references/architecture.md",
        "references/security.md",
        "references/deployment.md",
        "references/fresh-install.md",
        "references/cloudflare.md",
        "references/operations.md",
        "references/compatibility.md",
        "assets/config.json.example",
        "assets/Caddyfile.example",
        "assets/xray.json.example",
        "assets/vps-proxy-sub.service",
        "assets/versions.lock.example",
    ]:
        if not (root / required).is_file():
            errors.append(f"missing required resource: {required}")

    if errors:
        for error in errors:
            print(error, file=sys.stderr)
        return 1
    print(f"skill valid: {root}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
