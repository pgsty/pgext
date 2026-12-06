#!/usr/bin/env python3
"""Regression checks for complete, consistent release-note ingestion."""
import contextlib
import csv
import importlib.util
import io
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
SPEC = importlib.util.spec_from_file_location(
    "changelog", Path(__file__).with_name("changelog.py")
)
changelog = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(changelog)


def table(rows, date="2026-04-19"):
    return (
        f"## {date}\n\n"
        "| Package | Old | New | Comment |\n"
        "|:--------|:----|:----|:--------|\n"
        + "\n".join(rows) + "\n"
    )


class ChangelogTest(unittest.TestCase):
    def test_package_homonym_and_identical_primary_on_both_sides(self):
        names = {"http": "pg_http", "pg_http": "alohadb", "anon": "pg_anon", "timeit": "timeit",
                 "timeseries": "pg_timeseries", "ts_fdw": "timeseries"}
        catalog = (names, set(names.values()), {"pg_anon": {"anon"}}, {"pg_http", "pg_anon", "pg_timeseries"})
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            release = root / "content" / "release"
            release.mkdir(parents=True)
            primary = "| pg_anon | 3.3.2-1 | 3.3.2-2 | PG19 |"
            for side in ("rpm", "deb"):
                rows = ["| pg_http | 1.7.1 | 1.7.2 | PG19 |", "| timeseries | 0.2.0 | 0.2.1 | PG18 |", primary]
                if side == "deb":
                    rows.extend([
                        "| postgresql_anonymizer | 1.3.2 | 1.3.2 | legacy SQL 1.3.2 |",
                        "| pg_timeit | 1.0 | 1.0 | rebuild |",
                    ])
                for suffix in (".md", ".zh.md"):
                    (release / (side + suffix)).write_text(table(rows), encoding="utf-8")
            output = root / "changelog.csv"
            with (
                patch.object(changelog, "ROOT", root),
                patch.object(changelog, "OUTPUT", output),
                patch.object(changelog, "load_catalog", return_value=catalog),
                contextlib.redirect_stdout(io.StringIO()),
            ):
                self.assertEqual(changelog.main(["-D", str(root)]), 0)
            with output.open(newline="", encoding="utf-8") as stream:
                records = {r["pkg"]: r for r in csv.DictReader(stream)}
            self.assertEqual(set(records), {"pg_http", "pg_anon", "timeit", "pg_timeseries"})
            self.assertEqual(records["pg_anon"]["note_en"], "PG19; legacy SQL 1.3.2")
            self.assertEqual(records["pg_anon"]["note_zh"], "PG19；legacy SQL 1.3.2")

    def test_date_headings_with_hugo_attributes(self):
        row = "| vector | - | 0.8.0 | new |"
        with tempfile.TemporaryDirectory() as temp:
            path = Path(temp) / "rpm.md"
            path.write_text(
                table([row], '2026-11-28 {.update date="2026-11-28"}')
                + table([row], "2026-11-27"),
                encoding="utf-8",
            )
            batches = changelog.parse_tables(path)
            self.assertEqual(list(batches), ["2026-11-28", "2026-11-27"])
            self.assertEqual(batches["2026-11-28"], batches["2026-11-27"])

    def test_invalid_sources_leave_previous_csv_intact(self):
        row = "| postgis | 3.6.2 | 3.6.3 | bump |"
        other = "| pgvector | - | 0.8.0 | new |"
        cases = {
            "Chinese-only row": (table([row]), table([row, other])),
            "English-only row": (table([row, other]), table([row])),
            "Chinese-only batch": (table([row]), table([row]) + table([other], "2026-04-20")),
            "English-only batch": (table([row]) + table([other], "2026-04-20"), table([row])),
            "version mismatch": (table([row]), table([row.replace("3.6.2", "3.6.1")])),
            "conflicting duplicates": (
                table([row, row.replace("3.6.3", "3.6.4")]),
                table([row, row.replace("3.6.3", "3.6.4")]),
            ),
            "missing column": (table(["| postgis | 3.6.2 | 3.6.3 |"]), table([row])),
            "empty name": (table([row.replace("postgis", "")]), table([row.replace("postgis", "")])),
        }
        for name, (en, zh) in cases.items():
            with self.subTest(name=name), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                release = root / "content" / "release"
                release.mkdir(parents=True)
                for side in ("rpm", "deb"):
                    (release / f"{side}.md").write_text(en, encoding="utf-8")
                    (release / f"{side}.zh.md").write_text(zh, encoding="utf-8")
                output = root / "changelog.csv"
                output.write_text("previous validated output\n", encoding="utf-8")
                with patch.object(changelog, "OUTPUT", output):
                    with self.assertRaises(ValueError):
                        changelog.main(["-D", str(root)])
                self.assertEqual(output.read_text(), "previous validated output\n")

    def test_reordered_twins_preserve_versions_notes_and_side_differences(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            sources = {
                "rpm.md": table(["| postgis | 3.6.2 | 3.6.3-2 | RPM build |"]),
                "rpm.zh.md": table(["| postgis | 3.6.2 | 3.6.3-2 | RPM 构建 |"]),
                "deb.md": table([
                    "| postgis | 3.6.2 | 3.6.3-1 | DEB build |",
                    "| vector | - | [0.8.0](https://example.org/release) | new |",
                ]),
                "deb.zh.md": table([
                    "| `vector` | — | 0.8.0 | 新增 |",
                    "| postgis | 3.6.2 | 3.6.3-1 | DEB 构建 |",
                ]),
            }
            site = root / "site"
            release = site / "content" / "release"
            release.mkdir(parents=True)
            for name, text in sources.items():
                (release / name).write_text(text, encoding="utf-8")
            output = root / "changelog.csv"
            catalog = ({"postgis": "postgis", "vector": "pgvector"}, {"postgis", "pgvector"}, {}, {"postgis", "pgvector"})
            with (
                patch.object(changelog, "ROOT", root),
                patch.dict("os.environ", {"PGEXT_SITE_DIR": str(site)}),
                patch.object(changelog, "OUTPUT", output),
                patch.object(changelog, "load_catalog", return_value=catalog),
                contextlib.redirect_stdout(io.StringIO()),
            ):
                self.assertEqual(changelog.main([]), 0)
            with output.open(newline="", encoding="utf-8") as stream:
                rows = list(csv.DictReader(stream))
            self.assertEqual([r["pkg"] for r in rows], ["pgvector", "postgis"])
            self.assertEqual((rows[0]["old_ver"], rows[0]["new_ver"], rows[0]["note_zh"]), ("", "0.8.0", "新增"))
            self.assertEqual(rows[1]["new_ver"], "3.6.3-2")
            self.assertEqual(rows[1]["note_en"], "RPM build; DEB build; RPM 3.6.3-2, DEB 3.6.3-1")
            self.assertEqual(rows[1]["note_zh"], "RPM 构建；DEB 构建；RPM 3.6.3-2，DEB 3.6.3-1")


if __name__ == "__main__":
    unittest.main()
