#!/usr/bin/env python3
"""Count implementation lines in the Go sources and check README.md.

An implementation line is a non-blank line in a non-test .go file (a file whose
name does not end in _test.go) whose trimmed content does not start with //.
The count is compared with the number quoted in README.md; a mismatch exits
non-zero and reports both numbers. Uses only the Python standard library.
"""

import argparse
import re
import sys
from pathlib import Path

QUOTED_LINES_RE = re.compile(r"(\d[\d,]*) lines of implementation Go")


def count_implementation_lines(root: Path) -> int:
    total = 0
    for path in sorted(root.rglob("*.go")):
        if not path.is_file() or path.name.endswith("_test.go"):
            continue
        if any(part.startswith(".") for part in path.relative_to(root).parts):
            continue
        for line in path.read_text(encoding="utf-8").splitlines():
            stripped = line.strip()
            if stripped and not stripped.startswith("//"):
                total += 1
    return total


def read_quoted_count(readme: Path) -> int:
    match = QUOTED_LINES_RE.search(readme.read_text(encoding="utf-8"))
    if not match:
        raise ValueError(f"could not find the quoted Go line count in {readme}")
    return int(match.group(1).replace(",", ""))


def main(argv=None) -> int:
    default_root = Path(__file__).resolve().parent.parent
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=default_root,
                        help="repository root (default: the parent of this script)")
    parser.add_argument("--readme", type=Path,
                        help="README to check (default: README.md under --root)")
    args = parser.parse_args(argv)

    root = args.root.resolve()
    readme = (args.readme or root / "README.md").resolve()
    count = count_implementation_lines(root)
    try:
        quoted = read_quoted_count(readme)
    except (OSError, ValueError) as exc:
        print(f"error: {exc}", file=sys.stderr)
        return 1

    print(f"{count} implementation lines in Go sources (excluding *_test.go)")
    print(f"checked {readme}: {quoted} lines quoted")
    if count != quoted:
        print(
            f"error: {readme} quotes {quoted} lines, but the Go sources contain "
            f"{count} implementation lines",
            file=sys.stderr,
        )
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
