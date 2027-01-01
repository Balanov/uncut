#!/usr/bin/env python3
"""Tests for bench/lines.py using temporary fixtures."""

import importlib.util
import tempfile
import unittest
from pathlib import Path

MODULE_PATH = Path(__file__).resolve().parent / "lines.py"
SPEC = importlib.util.spec_from_file_location("bench_lines", MODULE_PATH)
lines = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(lines)


class LinesTest(unittest.TestCase):
    def test_counts_non_blank_non_comment_go_lines_excluding_tests(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "cmd").mkdir()
            (root / "cmd" / "main.go").write_text(
                "package main\n\n// comment\nfunc main() {\n\tprintln(1)\n}\n",
                encoding="utf-8",
            )
            (root / "cmd" / "main_test.go").write_text(
                "package main\nfunc TestMain() {}\n", encoding="utf-8"
            )
            self.assertEqual(lines.count_implementation_lines(root), 4)

    def test_main_passes_when_readme_matches(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "main.go").write_text("package main\nfunc main() {}\n", encoding="utf-8")
            readme = root / "README.md"
            readme.write_text("It is 2 lines of implementation Go.\n", encoding="utf-8")
            self.assertEqual(lines.main(["--root", str(root)]), 0)

    def test_main_fails_and_reports_both_numbers_on_mismatch(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "main.go").write_text("package main\nfunc main() {}\n", encoding="utf-8")
            readme = root / "README.md"
            readme.write_text("It is 7 lines of implementation Go.\n", encoding="utf-8")
            self.assertEqual(lines.main(["--root", str(root)]), 1)


if __name__ == "__main__":
    unittest.main()
