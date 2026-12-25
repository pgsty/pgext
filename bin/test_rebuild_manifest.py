#!/usr/bin/env python3
import collections
import csv
import importlib.util
import pathlib
import sys
import tempfile
import unittest
from unittest import mock


sys.dont_write_bytecode = True
MODULE_PATH = pathlib.Path(__file__).with_name("rebuild_manifest.py")
spec = importlib.util.spec_from_file_location("rebuild_manifest", MODULE_PATH)
manifest = importlib.util.module_from_spec(spec)
spec.loader.exec_module(manifest)

ALL_PG = "{19,18,17,16,15}"


def catalog_row(name, package=None, **changes):
    row = {
        "name": name,
        "pkg": package or name,
        "repo": "PGDG",
        "rpm_repo": "PGDG",
        "deb_repo": "PGDG",
        "rpm_pg": ALL_PG,
        "deb_pg": ALL_PG,
        "pg_ver": ALL_PG,
        "version": "1.3.1",
        "rpm_ver": "1.3.1",
        "deb_ver": "1.3.1",
    }
    row.update(changes)
    return row


def mobility_rows():
    return [catalog_row("mobilitydb"), catalog_row("mobilitydb_datagen", "mobilitydb")]


def official_mobility_packages():
    # Native PGDG samples: Jammy 1.2 lacks DataGen; other platforms have 1.3.
    # The official Jammy PG18 binary is absent on both architectures.
    packages = {}
    for platform in manifest.DEB_PLATFORMS:
        for pg in range(15, 20):
            if platform.startswith("u22.") and pg == 18:
                continue
            version = "1.2.0-2.pgdg22.04+1" if platform.startswith("u22.") and pg < 19 else "1.3.0-1.pgdg12+1"
            packages[("deb", "mobilitydb", platform, pg)] = {version}
    return packages


class CatalogConnectionTest(unittest.TestCase):
    def test_psql_defaults_and_overrides(self):
        for value, expected in [("", "pgext"), ("other", "other"), ("service=custom", "service=custom")]:
            with self.subTest(value=value), mock.patch.dict("os.environ", {"PGURL": value}):
                self.assertEqual(manifest.psql_cmd("-At"), ["psql", "-X", "-d", expected, "-At"])


class PGDGSupplementPolicyTest(unittest.TestCase):
    def test_pg19_target_replaces_pg14(self):
        self.assertEqual(manifest.parse_pg_array("{14,18,19,20}"), [18, 19])

    def test_targets_match_embedded_catalog(self):
        root = MODULE_PATH.parent.parent
        with (root / "db/pg.csv").open() as stream:
            pgs = {int(row["pg"]) for row in csv.DictReader(stream) if row["active"] == "t"}
        self.assertEqual(pgs, set(range(manifest.PG_MIN, manifest.PG_MAX + 1)))
        with (root / "db/os.csv").open() as stream:
            platforms = {row["os"] for row in csv.DictReader(stream) if row["active"] == "t"}
        self.assertEqual(platforms, set(manifest.RPM_PLATFORMS + manifest.DEB_PLATFORMS))
        self.assertEqual(len(platforms) * len(pgs), 80)
        for fmt, jobs in manifest.SUPPORT.items():
            for package, _, versions, _, _, _ in jobs:
                self.assertTrue(set(versions) <= pgs, (fmt, package, versions))

    def test_pg19_gaps_and_retired_platforms(self):
        rows = [catalog_row("vector", "pgvector")]
        self.assertEqual(manifest.pgdg_build_reasons("rpm", rows, "el9.x86_64", 19, {}),
                         ("missing_package:pgvector",))
        self.assertEqual(manifest.pgdg_build_reasons("rpm", rows, "el9.x86_64", 14, {}), ())
        self.assertEqual(manifest.pgdg_build_reasons("rpm", rows, "el8.x86_64", 19, {}), ())

    def test_retired_only_catalog_never_emits_unversioned_jobs(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            (root / "db").mkdir()
            catalog = root / "db/extension.csv"
            row = catalog_row("retired", state="available", source="retired-1.tar.gz", extra="{}",
                              repo="PIGSTY", rpm_repo="PIGSTY", deb_repo="PIGSTY",
                              rpm_pkg="retired_$v", deb_pkg="postgresql-$v-retired",
                              pg_ver="{14}", rpm_pg="{14}", deb_pg="{14}")
            with catalog.open("w", newline="") as stream:
                writer = csv.DictWriter(stream, fieldnames=list(row))
                writer.writeheader()
                writer.writerow(row)
            argv = ["rebuild_manifest", "--run-id", "retired-test", "--pgext-repo", str(root),
                    "--output", str(root / "out")]
            with (
                mock.patch.object(sys, "argv", argv),
                mock.patch.object(manifest, "load_catalog_db_export", return_value=(catalog.read_bytes(), "fixture")),
                mock.patch.object(manifest, "load_pgdg_state", return_value=({}, {})),
                mock.patch.object(manifest, "git_status", return_value=""),
                mock.patch.object(manifest, "git_head", return_value="a" * 40),
                mock.patch.object(manifest, "recipe_inventory", return_value={"retired"}),
                mock.patch.object(manifest, "map_recipe", return_value=("retired", "exact")),
                mock.patch.object(manifest, "SUPPORT", {"rpm": [], "deb": []}),
            ):
                self.assertEqual(manifest.main(), 0)
            self.assertEqual((root / "out/build-manifest.jsonl").read_text(), "")

    def test_openhalo_jobs_use_versioned_recipe(self):
        with (MODULE_PATH.parent.parent / "db/extension.csv").open() as stream:
            row = next(r for r in csv.DictReader(stream) if r["name"] == "aux_mysql")
        with tempfile.TemporaryDirectory() as work:
            root = pathlib.Path(work)
            args = mock.Mock(rpm_repo=root, deb_repo=root, source_root=root)
            for fmt, platforms in (("rpm", manifest.RPM_PLATFORMS), ("deb", manifest.DEB_PLATFORMS)):
                path = root / manifest.recipe_path(fmt, "openhalodb-19")
                if fmt == "deb":
                    path /= "Makefile"
                path.parent.mkdir(parents=True)
                path.touch()
                jobs, unmatched = [], []
                manifest._schedule_extension_jobs(
                    fmt, platforms, [row], manifest.recipe_inventory(fmt, root, root), {}, {fmt: "abc"},
                    args, jobs, unmatched, [], [], {fmt: set()}, {fmt: set()}, {fmt: set()}, collections.Counter())
                self.assertEqual(unmatched, [])
                self.assertCountEqual([j["platform"] for j in jobs], [p for p in platforms if not p.startswith("el8.")])
                for job in jobs:
                    self.assertEqual(job["build_class"], "kernel_tools")
                    self.assertEqual(job["pg_versions"], [19])
                    self.assertEqual(job["package"], "openhalodb-$v")

    def test_kernel_sources_follow_platform_and_native_minor(self):
        with tempfile.TemporaryDirectory() as work:
            root = pathlib.Path(work)
            (root / "SPECS").mkdir()
            (root / "SPECS/pgtde.spec").write_text(
                "%global pgversion 18.7\n%if 0%{?rhel} == 8 && 0%{?pgmajorversion} == 18\n"
                "%global pgversion 18.6\n%endif\n")
            (root / "pgtde").mkdir()
            (root / "pgtde/versions.mk").write_text("PG_VERSION ?= 18.7\n")
            row = catalog_row("pg_tde", source="pgtde-18.6-vector-1.0.0.sources.sha256 "
                              "pgtde-18.7-vector-1.0.0.sources.sha256")
            for fmt, platform, minor in (("rpm", "el8.x86_64", 6), ("rpm", "el9.aarch64", 7), ("deb", "d12", 7)):
                sources, _ = manifest.source_list(fmt, "pgtde-$v", "pgtde", [row], [18], platform, root, root)
                self.assertEqual(sources[0], f"pgtde-18.{minor}-vector-1.0.0.sources.sha256")
            (root / "SPECS/pgedge.spec").write_text("%global pgversion 19.0\n")
            (root / "pgedge").mkdir()
            (root / "pgedge/versions.mk").write_text("PG_VERSION ?= 19.1\n")
            for fmt, minor in (("rpm", 0), ("deb", 1)):
                args = (fmt, "pgedge-$v", "pgedge", [catalog_row("spock", source="spock.tar.gz")])
                sources, _ = manifest.source_list(*args, [19], "el9", root, root)
                self.assertEqual(sources, [f"postgresql-19.{minor}.tar.gz", "spock.tar.gz"])
                with self.assertRaisesRegex(ValueError, "PG20"):
                    manifest.source_list(*args, [20], "el9", root, root)

    def test_pg_strom_rpm_gap_uses_current_recipe_and_minor_compatible_platforms(self):
        rows = [catalog_row("pg_strom")]
        inventory = {"pg_strom_6", "pg_strom"}
        self.assertEqual(
            manifest.map_recipe("rpm", "pg_strom_$v", rows, inventory),
            ("pg_strom_6", "explicit_alias"),
        )
        self.assertIsNone(manifest.map_recipe("rpm", "pg_strom_$v", rows, {"pg_strom"})[0])
        packages = {("rpm", "pg_strom", "el10.x86_64", 17): {"6.1-4PGDG"}}
        gaps = {
            (platform, pg)
            for platform in manifest.RPM_PLATFORMS
            for pg in range(15, 20)
            if manifest.pgdg_build_reasons("rpm", rows, platform, pg, packages)
        }
        self.assertEqual(
            gaps,
            {(os, pg) for os in ("el9.x86_64", "el10.x86_64") for pg in range(15, 20)}
            - {("el10.x86_64", 17)},
        )

    def test_pg_strom_and_statviz_catalog_sources(self):
        root = pathlib.Path(".")
        row = catalog_row(
            "pg_strom", source="pg_strom-6.2.0.tar.gz pg_strom-6.1.0.tar.gz",
            extra='{"package_versions":{"15":"6.1","16":"6.1","17":"6.2","18":"6.2","19":"6.2"}}',
        )
        for majors, version in [([15, 16], "6.1"), ([17, 18, 19], "6.2")]:
            sources, _ = manifest.source_list(
                "rpm", "pg_strom_$v", "pg_strom_6", [row], majors, "el9.x86_64", root, root,
            )
            self.assertEqual(sources, [f"pg_strom-{version}.0.tar.gz"])
        row = catalog_row("pg_statviz", source="pg_statviz-1.3.tar.gz", id="6090", deb_ver="1.3")
        sources, _ = manifest.source_list(
            "deb", "postgresql-$v-statviz", "pg_statviz", [row], [19], "u22.aarch64", root, root,
        )
        self.assertEqual(sources, ["pg_statviz-1.3.tar.gz"])
        self.assertIn("version=1.3", manifest.release_policy("deb", "pg_statviz", "u22.aarch64", [row], True))

    def test_staged_recipe_does_not_reuse_published_binary_version(self):
        row = catalog_row("documentdb", rpm_ver="1.2", deb_ver="1.2", version="1.3",
                          source="documentdb-1.3-0.tar.gz pcre2-10.49.tar.gz")
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            (root / "SPECS").mkdir()
            (root / "SPECS/documentdb.spec").write_text("Version: 1.3\n")
            (root / "documentdb/debian").mkdir(parents=True)
            (root / "documentdb/debian/changelog").write_text("documentdb (1.3-1PGSTY) unstable; urgency=medium\n")
            for fmt, platform in [("rpm", "el9.x86_64"), ("deb", "u24.aarch64")]:
                def policy(archive, gap=False):
                    return manifest.release_policy(
                        fmt, "documentdb", platform, [row], gap, recipe_root=root, primary_source=archive,
                    )

                self.assertIn("version=1.3;", policy("documentdb-1.3-0.tar.gz"))
                self.assertIn("version=1.2;", policy("other-1.3.tar.gz"))
                self.assertIn("version=1.2;", policy("documentdb-1.3-0.tar.gz", gap=True))
                with mock.patch.dict(row, source="documentdb-1.2-0.tar.gz"):
                    self.assertIn("version=1.2;", policy("documentdb-1.3-0.tar.gz"))
            self.assertEqual((row["rpm_ver"], row["deb_ver"]), ("1.2", "1.2"))

    def test_h3_pigsty_build_uses_catalog_extension_and_pinned_core_sources(self):
        row = catalog_row(
            "h3", "pg_h3", id="1530", lead="t", lead_ext="h3",
            source="h3-pg-4.5.0.tar.gz h3-4.5.0.tar.gz",
            repo="PIGSTY", rpm_repo="PIGSTY", deb_repo="PIGSTY",
        )
        sources, conflicts = manifest.source_list(
            "rpm", "h3-pg_$v", "h3-pg", [row], [15, 16, 17, 18, 19], "el9.x86_64", pathlib.Path("."), pathlib.Path(".")
        )
        self.assertEqual(sources, ["h3-pg-4.5.0.tar.gz", "h3-4.5.0.tar.gz"])
        self.assertEqual(conflicts, [])

    def test_native_recipe_limits_and_per_major_targets(self):
        with tempfile.TemporaryDirectory() as work:
            root = pathlib.Path(work)
            (root / "Makefile").write_text(
                "./build pg_net 15 16 17 18 $(if $(filter 9,$(shell rpm -E %rhel)),19) # EL9 only\n"
                "./build postgis 15 16 17 18 $(if $(filter 9 10,$(shell rpm -E '%{?rhel}')),19)\n")
            for os_name in ("el8", "el9", "el10"):
                majors = manifest.recipe_majors("rpm", root, "postgis", os_name)
                self.assertEqual(19 in majors, os_name != "el8")
            (root / "SPECS").mkdir()
            (root / "SPECS/pg_net.spec").write_text(
                "%if 0%{?rhel} && 0%{?rhel} < 9\n%{error:requires EL9}\n%endif\n")
            age = root / "age/debian"
            age.mkdir(parents=True)
            (age / "pgversions").write_text("17\n18\n")
            self.assertEqual(manifest.recipe_majors("rpm", root, "pg_net", "el8"), set())
            self.assertIn(19, manifest.recipe_majors("rpm", root, "pg_net", "el9"))
            self.assertNotIn(19, manifest.recipe_majors("rpm", root, "pg_net", "el10"))
            self.assertEqual(manifest.recipe_majors("deb", root, "age", "u24"), {17, 18})
            for recipe in ("ivorysql", "pgtde"):
                self.assertEqual(manifest.build_target("deb", recipe, [19]), f"{recipe}-19")

    def test_native_sources_can_lead_packaged_catalog(self):
        row = catalog_row("pgrdf", source="pgrdf-0.6.41.tar.gz")
        with tempfile.TemporaryDirectory() as work:
            root = pathlib.Path(work)
            (root / "pgrdf").mkdir()
            (root / "pgrdf/Makefile").write_text("TARBALL := pgrdf-0.6.44.tar.gz\n")
            (root / "SPECS").mkdir()
            (root / "SPECS/pgrdf.spec").write_text(
                "Version: 0.6.44\nSource0: %{sname}-%{version}.tar.gz\n")
            for fmt in ("rpm", "deb"):
                sources, _ = manifest.source_list(fmt, "", "pgrdf", [row], [19], "", root, root)
                self.assertEqual(sources, ["pgrdf-0.6.44.tar.gz"])
            (root / "pgtde").mkdir()
            (root / "pgtde/versions.mk").write_text("PG_VERSION ?= 19.0\n")
            (root / "pgtde-19.0.sources.sha256").write_text("a" * 64 + "  kernel19.tar.gz\n")
            row["source"] = "pgtde-19.0.sources.sha256 kernel19.tar.gz pgtde-18.7.sources.sha256 kernel18.tar.gz"
            sources, _ = manifest.source_list("deb", "pgtde-$v", "pgtde", [row], [19], "u24", root, root)
            self.assertEqual(sources, ["pgtde-19.0.sources.sha256", "kernel19.tar.gz", "pgtde-pg-config", "pgtde-sfcgal-config"])

    def test_split_kernel_does_not_consume_legacy_sources(self):
        with tempfile.TemporaryDirectory() as work:
            root = pathlib.Path(work)
            (root / "pgtde").mkdir()
            (root / "pgtde/versions.mk").write_text("PG_VERSION := 18.7\n")
            self.assertEqual(manifest.kernel_version("deb", root, "pgtde", 18, "d12"), "18.7")
            (root / "pgtde/Makefile").write_text("include ../kernels/kernel.mk\n")
            (root / "SPECS").mkdir()
            (root / "SPECS/pgtde.spec").write_text("Source91: pg-sources.json\n")
            for fmt in ("deb", "rpm"):
                with self.assertRaisesRegex(ValueError, "split kernel"):
                    manifest.source_list(fmt, "", "pgtde", [], [18], "", root, root)

    def test_h3_companion_does_not_invent_gaps_in_lead_only_matrix(self):
        rows = [catalog_row("h3", "pg_h3"), catalog_row("h3_postgis", "pg_h3")]
        # The fixture models packages containing both h3 and h3_postgis.
        real_gaps = {("el9.x86_64", 17), ("el9.x86_64", 18)}
        packages = {
            ("rpm", "pg_h3", platform, pg): {"4.2.3-1PGDG.rhel9"}
            for platform in manifest.RPM_PLATFORMS
            for pg in range(15, 20)
            if (platform, pg) not in real_gaps
        }
        selected = {
            (platform, pg)
            for platform in manifest.RPM_PLATFORMS
            for pg in range(15, 20)
            if manifest.pgdg_build_reasons("rpm", rows, platform, pg, packages)
        }
        self.assertEqual(selected, real_gaps)

    def test_mobility_active_companion_gaps_and_security_exceptions(self):
        packages = official_mobility_packages()
        selected, companions, security, missing_packages = set(), set(), set(), set()
        for platform in manifest.DEB_PLATFORMS:
            for pg in range(15, 20):
                reasons = manifest.pgdg_build_reasons("deb", mobility_rows(), platform, pg, packages)
                coordinate = (platform, pg)
                if reasons:
                    selected.add(coordinate)
                if "missing_companion:mobilitydb_datagen" in reasons:
                    companions.add(coordinate)
                if "security:CVE-2026-102639" in reasons:
                    security.add(coordinate)
                if "missing_package:mobilitydb" in reasons:
                    missing_packages.add(coordinate)
        self.assertEqual(companions, {
            (platform, pg) for platform in ("u22.x86_64", "u22.aarch64") for pg in range(15, 18)
        })
        self.assertEqual(security, {
            (platform, 18) for platform in manifest.DEB_PLATFORMS if not platform.startswith("u22.")
        })
        self.assertEqual(missing_packages, {("u22.x86_64", 18), ("u22.aarch64", 18)})
        self.assertEqual(len(selected), 16)

    def test_datagen_gap_ends_when_released_pgdg_13_bundle_is_available(self):
        key = ("deb", "mobilitydb", "u22.x86_64", 15)
        packages = {key: {"1.2.0-2.pgdg22.04+1", "1.3.0~rc1-1.pgdg22.04+1"}}
        self.assertIn("missing_companion:mobilitydb_datagen",
                      manifest.pgdg_build_reasons("deb", mobility_rows(), key[2], 15, packages))
        packages[key].add("1.3.0-1.pgdg22.04+1")
        self.assertEqual(manifest.pgdg_build_reasons("deb", mobility_rows(), key[2], 15, packages), ())

    def test_security_exception_ends_with_fixed_package_even_when_old_package_remains(self):
        packages = official_mobility_packages()
        for platform in manifest.DEB_PLATFORMS:
            if platform.startswith("u22."):
                continue
            key = ("deb", "mobilitydb", platform, 18)
            packages[key].add("1.3.1-1.pgdg12+1")
            self.assertEqual(manifest.pgdg_build_reasons("deb", mobility_rows(), platform, 18, packages), ())

    def test_unknown_and_prerelease_packages_do_not_end_security_exception(self):
        key = ("deb", "mobilitydb", "d12.x86_64", 18)
        for candidate in ("unknown", "1.3.1~rc1-1.pgdg12+1", "1.3.1rc1-1.pgdg12+1",
                          "1.3.1-rc1", "1.3.1~beta1-1.pgdg12+1", "1.4.0~alpha1-1.pgdg12+1"):
            with self.subTest(candidate=candidate):
                packages = {key: {"1.3.0-1.pgdg12+1", candidate}}
                self.assertEqual(manifest.pgdg_build_reasons("deb", mobility_rows(), key[2], 18, packages),
                                 ("security:CVE-2026-102639",))

    def test_fixed_version_uses_numeric_release_and_not_epoch_or_lexical_order(self):
        key = ("deb", "mobilitydb", "d12.x86_64", 18)
        for fixed in ("1.3.10-1.pgdg12+1", "1.10.0-1.pgdg12+1", "1.3.1+dfsg-1.pgdg12+1"):
            with self.subTest(fixed=fixed):
                self.assertEqual(manifest.pgdg_build_reasons(
                    "deb", mobility_rows(), key[2], 18, {key: {fixed}}), ())
        self.assertIn("security:CVE-2026-102639", manifest.pgdg_build_reasons(
            "deb", mobility_rows(), key[2], 18, {key: {"2:1.3.0-1.pgdg12+1"}}))

    def test_security_policy_does_not_expand_to_old_pg_or_rpm(self):
        for fmt, platform, pg in (("deb", "d12.x86_64", 17), ("rpm", "el9.x86_64", 18)):
            with self.subTest(fmt=fmt, pg=pg):
                packages = {(fmt, "mobilitydb", platform, pg): {"1.3.0-1.pgdg12+1"}}
                self.assertEqual(manifest.pgdg_build_reasons(fmt, mobility_rows(), platform, pg, packages), ())

    def test_mobility_12_only_is_a_companion_gap_without_unproven_cve_claim(self):
        key = ("deb", "mobilitydb", "u22.x86_64", 18)
        packages = {key: {"1.2.0-2.pgdg22.04+1"}}
        reasons = manifest.pgdg_build_reasons("deb", mobility_rows(), key[2], 18, packages)
        self.assertEqual(reasons, ("missing_companion:mobilitydb_datagen",))
        self.assertEqual(manifest.supplement_origin("PGDG", reasons), "catalog_pgdg_gap")

    def test_only_rows_declaring_this_pg_are_required(self):
        key = ("deb", "mobilitydb", "u22.x86_64", 15)
        for declarations in ({"deb_pg": "{18}"}, {"pg_ver": "{18}"}):
            with self.subTest(declarations=declarations):
                rows = [catalog_row("mobilitydb"),
                        catalog_row("mobilitydb_datagen", "mobilitydb", **declarations)]
                self.assertEqual(manifest.pgdg_build_reasons(
                    "deb", rows, key[2], 14, {key: {"1.2.0-2.pgdg22.04+1"}}), ())

    def test_no_declared_row_does_not_schedule_a_job(self):
        rows = [catalog_row("h3", "pg_h3", pg_ver="{18}", rpm_pg="{18}")]
        self.assertEqual(manifest.pgdg_build_reasons("rpm", rows, "el8.x86_64", 14, {}), ())

    def test_pgdg_vector_086_prevents_general_local_087_override(self):
        rows = [catalog_row("vector", "pgvector", version="0.8.7", deb_ver="0.8.7")]
        packages = {("deb", "pgvector", "u22.x86_64", 18): {"0.8.6-1.pgdg22.04+2"}}
        self.assertEqual(manifest.pgdg_build_reasons("deb", rows, "u22.x86_64", 18, packages), ())

    def test_overall_pgdg_label_does_not_override_deb_pigsty_primary(self):
        rows = [catalog_row("topn", repo="PGDG", deb_repo="PIGSTY")]
        packages = {("deb", "topn", "u22.x86_64", 18): {"2.7.1-1.pgdg22.04+1"}}
        self.assertEqual(manifest.pgdg_build_reasons("deb", rows, "u22.x86_64", 18, packages),
                         ("format_primary",))

    def test_format_specific_package_keys_do_not_cross_cover(self):
        packages = {("rpm", "mobilitydb", "u22.x86_64", 15): {"1.3.1-1PGDG"}}
        self.assertEqual(manifest.pgdg_build_reasons("deb", mobility_rows(), "u22.x86_64", 15, packages),
                         ("missing_package:mobilitydb",))

    def test_loader_preserves_raw_versions_and_lead_package_identity(self):
        facts = ("deb|mobilitydb|u22.x86_64|14|1.2.0-2.pgdg22.04+1\n"
                 "deb|mobilitydb|d12.x86_64|18|1.3.1~rc1-1.pgdg12+1\n"
                 "rpm|pg_h3|el9.x86_64|18|4.2.3-1PGDG.rhel9")
        with mock.patch.object(manifest, "run_text", side_effect=[facts, "deb.pgdg|before/after"]):
            packages, stamps = manifest.load_pgdg_state()
        self.assertEqual(packages[("deb", "mobilitydb", "d12.x86_64", 18)], {"1.3.1~rc1-1.pgdg12+1"})
        self.assertEqual(packages[("rpm", "pg_h3", "el9.x86_64", 18)], {"4.2.3-1PGDG.rhel9"})
        self.assertEqual(stamps, {"deb.pgdg": "before/after"})

    def test_security_manifest_metadata_does_not_claim_gap_only(self):
        reasons = manifest.pgdg_build_reasons(
            "deb", mobility_rows(), "d12.x86_64", 18,
            {("deb", "mobilitydb", "d12.x86_64", 18): {"1.3.0-1.pgdg12+1"}})
        self.assertEqual(manifest.supplement_origin("PGDG", reasons), "catalog_pgdg_security_supplement")
        policy = manifest.release_policy("deb", "mobilitydb", "d12.x86_64", mobility_rows(), True, reasons)
        self.assertIn("CVE-2026-102639", policy)
        self.assertIn("PGDG stable >=1.3.1", policy)
        self.assertNotIn("PGDG-gap only", policy)
        self.assertEqual(manifest.supplement_origin("PGDG", ("missing_package:pg_h3",)), "catalog_pgdg_gap")
        self.assertEqual(manifest.supplement_origin("PIGSTY", ()), "catalog_pigsty")


if __name__ == "__main__":
    unittest.main()
