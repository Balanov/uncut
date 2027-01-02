#!/usr/bin/env python3
"""Count the implementation lines of Go and compare them with README.md.

An implementation line is any line of a .go file in this repository whose name
does not end in _test.go. Blank lines and comments count too, and so do the
files for every operating system, whatever system the script runs on. This is
the rule that gave the 837 lines README.md first quoted.

The script exits with status 1 when README.md quotes another number.
"""

import re
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
README = ROOT / "README.md"
CLAIM = re.compile(r"([\d,]+) lines of implementation Go")


def count_lines(root):
    return sum(
        len(path.read_bytes().splitlines())
        for path in root.rglob("*.go")
        if not path.name.endswith("_test.go")
    )


def main():
    counted = count_lines(ROOT)
    print(f"{counted} lines of implementation Go; checking {README}")

    claims = CLAIM.findall(README.read_text(encoding="utf-8"))
    if not claims:
        print("README.md does not quote a number of lines of implementation Go", file=sys.stderr)
        return 1
    wrong = [claim for claim in claims if int(claim.replace(",", "")) != counted]
    if wrong:
        print(f"README.md quotes {', '.join(wrong)} lines, but the sources have {counted}", file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    sys.exit(main())
