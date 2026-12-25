#!/usr/bin/env python3
"""Generate the run-scoped PostgreSQL package rebuild manifest.

The packaged extension catalog is the whitelist.  Explicit B10 support
components are the only allowed non-catalog additions.  Every other active
spec/recipe is classified as linux-owned, explicitly excluded, superseded, or
quarantined; it is never silently scheduled.
"""

from __future__ import annotations

import argparse
import collections
import csv
import functools
import hashlib
import json
import os
import pathlib
import re
import subprocess
from typing import Any


PG_MIN = 15
PG_MAX = 19

RPM_PLATFORMS = [
    "el8.x86_64",
    "el8.aarch64",
    "el9.x86_64",
    "el9.aarch64",
    "el10.x86_64",
    "el10.aarch64",
]
DEB_PLATFORMS = [
    "d12.x86_64",
    "d12.aarch64",
    "d13.x86_64",
    "d13.aarch64",
    "u22.x86_64",
    "u22.aarch64",
    "u24.x86_64",
    "u24.aarch64",
    "u26.x86_64",
    "u26.aarch64",
]

ALIASES = {
    "rpm": {
        "pg_strom_$v": "pg_strom_6",
        "pgedge-$v": "pgedge",
        "omnigres_$v": "omnigres",
        "onesparse_$v": "onesparse",
        "openhalodb-$v": "openhalodb-19",
        "postgresbson_$v": "postgresbson",
        "pgtde-$v": "pgtde",
    },
    "deb": {
        "pgedge-$v": "pgedge",
        "postgresql-$v-omnigres": "omnigres",
        "postgresql-$v-onesparse": "onesparse",
        "openhalodb-$v": "openhalodb-19",
        "postgresql-$v-pgbson": "postgresbson",
        "pgtde-$v": "pgtde",
    },
}

ALIAS_NOTES = {
    "pg_strom_$v": "pg_strom_6 builds PG15–19 for EL9/EL10 x86_64",
    "pgedge-$v": "pgedge bundles spock, lolor, and snowflake",
    "omnigres_$v": "one omnigres distribution provides multiple omni extensions",
    "postgresql-$v-omnigres": "one omnigres distribution provides multiple omni extensions",
    "onesparse_$v": "catalog distribution one_sparse is packaged by the onesparse recipe",
    "postgresql-$v-onesparse": "catalog distribution one_sparse is packaged by the onesparse recipe",
    "openhalodb-$v": "catalog family openhalo is packaged by openhalodb-19",
    "postgresbson_$v": "extension pgbson is packaged from the postgresbson source/root",
    "postgresql-$v-pgbson": "extension pgbson is packaged from the postgresbson source/root",
    "pgtde-$v": "extension pg_tde is provided by the pgtde kernel bundle",
}

# Non-catalog components explicitly allowed by B10.  Platform filters keep a
# support package only where an allowed consumer needs it.
SUPPORT = {
    "rpm": [
        ("graphblas", "graphblas", [], ["graphblas-10.5.3.tar.gz"], None, "graphblas"),
        ("lagraph", "lagraph", [], ["lagraph-1.2.2.tar.gz"], None, "graphblas"),
        ("scws", "scws", [], ["scws-1.2.3.tar.bz2"], None, "zhparser"),
        ("libfq", "libfq", [], ["libfq-0.6.2.tar.gz"], None, "libfq"),
        (
            "libduckdb",
            "libduckdb",
            [],
            ["libduckdb-1.5.6-amd64.tar.gz", "libduckdb-1.5.6-arm64.tar.gz"],
            None,
            "libduckdb",
        ),
        ("libpgfeutils15", "libpgfeutils15", [15], ["postgresql-15.20.tar.gz"], None, "libpgfeutils"),
        ("libpgfeutils16", "libpgfeutils16", [16], ["postgresql-16.16.tar.gz"], None, "libpgfeutils"),
        ("libpgfeutils17", "libpgfeutils17", [17], ["postgresql-17.12.tar.gz"], None, "libpgfeutils"),
        ("libpgfeutils18", "libpgfeutils18", [18], ["postgresql-18.7.tar.gz"], None, "libpgfeutils"),
        (
            "inchi",
            "inchi",
            [],
            ["inchi_1.07.5+dfsg.orig.tar.xz"],
            ["el9.x86_64", "el9.aarch64", "el10.x86_64", "el10.aarch64"],
            "rdkit",
        ),
        (
            "antlr4-runtime413",
            "antlr4-runtime413",
            [],
            ["antlr4-cpp-runtime-4.13.2-source.zip"],
            None,
            "babelfish",
        ),
        ("zlog", "zlog", [], ["zlog-1.2.20.tar.gz"], None, "polarstore"),
        (
            "polarstore",
            "polarstore",
            [],
            ["polarstore-1.2.42-d0c5dc6.tar.gz"],
            None,
            "polarstore",
        ),
    ],
    "deb": [
        ("graphblas", "graphblas", [], ["graphblas-10.5.3.tar.gz"], None, "graphblas"),
        ("lagraph", "lagraph", [], ["lagraph-1.2.2.tar.gz"], None, "graphblas"),
        ("scws", "scws", [], ["scws-1.2.3.tar.bz2"], None, "zhparser"),
        ("libfq", "libfq", [], ["libfq-0.6.2.tar.gz"], None, "libfq"),
        (
            "libduckdb",
            "libduckdb",
            [],
            ["libduckdb-1.5.6-amd64.tar.gz", "libduckdb-1.5.6-arm64.tar.gz"],
            None,
            "libduckdb",
        ),
        (
            "pgsodium-libsodium",
            "pgsodium-libsodium",
            [],
            ["libsodium-1.0.23.tar.gz"],
            None,
            "pgsodium",
        ),
        (
            "inchi",
            "inchi",
            [],
            [
                "inchi_1.07.5+dfsg-1.dsc",
                "inchi_1.07.5+dfsg.orig.tar.xz",
                "inchi_1.07.5+dfsg-1.debian.tar.xz",
            ],
            ["u26.x86_64", "u26.aarch64"],
            "rdkit",
        ),
        (
            "antlr4-runtime413",
            "antlr4_runtime413",
            [],
            ["antlr4-cpp-runtime-4.13.2-source.zip"],
            None,
            "babelfish",
        ),
        ("zlog", "zlog", [], ["zlog-1.2.20.tar.gz"], None, "polarstore"),
        (
            "polarstore",
            "polarstore",
            [],
            ["polarstore-1.2.42-d0c5dc6.tar.gz"],
            None,
            "polarstore",
        ),
    ],
}

SUPPORT_RECIPES = {
    "graphblas",
    "lagraph",
    "onesparse",
    "scws",
    "zhparser",
    "libfq",
    "libduckdb",
    "firebird_fdw",
    "libpgfeutils15",
    "libpgfeutils16",
    "libpgfeutils17",
    "libpgfeutils18",
    "pgactive",
    "pgsodium-libsodium",
    "pgsodium",
    "inchi",
    "rdkit",
    "antlr4-runtime413",
    "antlr4_runtime413",
    "zlog",
    "polarstore",
}

KERNEL_RECIPES = {
    "agensgraph",
    "babelfish",
    "cloudberry",
    "ivorysql",
    "openhalodb-19",
    "orioledb",
    "pgedge",
    "pgtde",
}

HEAVY_RECIPES = {
    "citus",
    "documentdb",
    "mobilitydb",
    "omnigres",
    "pg_duckdb",
    "pg_ducklake",
    "pg_lake",
    "pg_mooncake",
    "postgis",
    "timescaledb",
}

RPM_MAIN_BITCODE_RECIPES = {
    "acdat",
    "age",
    "aggs_for_arrays",
    "aggs_for_vecs",
    "argm",
    "asn1oid",
    "chkpass",
    "citus",
    "column_encrypt",
    "count_distinct",
    "cryptint",
    "datasketches",
    "dbt2",
    "ddsketch",
    "decoder_raw",
    "documentdb",
    "duckdb_fdw",
    "firebird_fdw",
    "first_last_agg",
    "floatfile",
    "floatvec",
    "hashtypes",
    "hydra",
    "icu_ext",
    "imgsmlr",
    "jdbc_fdw",
    "kafka_fdw",
    "log_fdw",
    "logical_ddl",
    "login_hook",
    "lower_quantile",
    "md5hash",
    "mongo_fdw",
    "nominatim_fdw",
    "numeral",
    "omnisketch",
    "onesparse",
    "online_advisor",
    "parray_gin",
    "passwordcheck_cracklib",
    "passwordpolicy",
    "periods",
    "permuteseq",
    "pg_accumulator",
    "pg_acl",
    "pg_arraymath",
    "pg_auth_mon",
    "pg_background",
    "pg_base36",
    "pg_base62",
    "pg_bigm",
    "pg_bikram_sambat",
    "pg_biscuit",
    "pg_bulkload",
    "pg_byteamagic",
    "pg_bzip",
    "pg_cheat_funcs",
    "pg_cjk_parser",
    "pg_clickhouse",
    "pg_cooldown",
    "pg_country",
    "pg_crash",
    "pg_csv",
    "pg_curl",
    "pg_currency",
    "pg_datasentinel",
    "pg_describe",
    "pg_dirtyread",
    "pg_disorder",
    "pg_duckdb",
    "pg_ducklake",
    "pg_duration",
    "pg_ecdsa",
    "pg_emailaddr",
    "pg_envvar",
    "pg_failover_slots",
    "pg_financial",
    "pg_fio",
    "pg_fsql",
    "pg_fts",
    "pg_geohash",
    "pg_gzip",
    "pg_hashids",
    "pg_hashlib",
    "pg_http",
    "pg_incremental",
    "pg_ivm",
    "pg_kpart",
    "pg_lake",
    "pg_liquid",
    "pg_local_cache",
    "pg_math",
    "pg_net",
    "pg_noset",
    "pg_orphaned",
    "pg_partman",
    "pg_pathcheck",
    "pg_plan_filter",
    "pg_prefix",
    "pg_protobuf",
    "pg_qos",
    "pg_query_rewrite",
    "pg_random",
    "pg_rational",
    "pg_readonly",
    "pg_redis_pubsub",
    "pg_regresql",
    "pg_relusage",
    "pg_retry",
    "pg_rewrite",
    "pg_roaringbitmap",
    "pg_roast",
    "pg_rrule",
    "pg_savior",
    "pg_semver",
    "pg_similarity",
    "pg_slug_gen",
    "pg_snakeoil",
    "pg_stat_monitor",
    "pg_statement_rollback",
    "pg_store_plans",
    "pg_strom_6",
    "pg_tde",
    "pg_textsearch",
    "pg_tiktoken_c",
    "pg_tle",
    "pg_tracing",
    "pg_track_optimizer",
    "pg_uint128",
    "pg_uri",
    "pg_variables",
    "pg_vault",
    "pg_vault_tde",
    "pg_wait_sampling",
    "pg_weighted_statistics",
    "pg_xxhash",
    "pg_zstd",
    "pgactive",
    "pgautofailover",
    "pgclone",
    "pgcollection",
    "pgcryptokey",
    "pgextwlist",
    "pgfincore",
    "pgjq",
    "pgl_ddl_deploy",
    "pglogical_ticker",
    "pgmemcache",
    "pgmeminfo",
    "pgmonitor",
    "pgmp",
    "pgnodemx",
    "pgpcre",
    "pgpdf",
    "pgproto",
    "pgqr",
    "pgsentinel",
    "pgsodium",
    "pgsphere",
    "pgspider_ext",
    "pgtt",
    "pguint",
    "pgunit",
    "pgvector",
    "pgxicor",
    "pljs",
    "pllua",
    "plpgsql_check",
    "plproxy",
    "plruby",
    "plv8",
    "plx",
    "pointcloud",
    "postbis",
    "postgresbson",
    "preprepare",
    "psql_bm25s",
    "q3c",
    "quantile",
    "rdf_fdw",
    "re2",
    "redis_fdw",
    "rum",
    "safeupdate",
    "sequential_uuids",
    "session_variable",
    "shacrypt",
    "smlar",
    "spat",
    "sqlite_fdw",
    "sslutils",
    "storage_engine",
    "supautils",
    "system_stats",
    "table_log",
    "temporal_tables",
    "toastinfo",
    "topn",
    "ulak",
    "url_encode",
    "vasco",
    "wal2mongo",
    "zhparser",
}

LINUX_OWNED = {
    "ansible",
    "haproxy",
    "nginx",
    "redis",
    "valkey",
    "docker-ce",
    "docker-ce-cli",
    "containerd.io",
    "docker-buildx-plugin",
    "docker-compose-plugin",
    "docker-ce-rootless-extras",
}

EXPLICIT_EXCLUDE = {
    "libpgfeutils14",
    "cri-dockerd",
    "hydra",
    "keepalived",
    "percona-telemetry-agent",
    "python3-cdiff",
    "pg_analytics",
    "pg_lakehouse",
    "promscale",
    "polardb",
}

EXPLICIT_QUARANTINE = {
    "neon",
    "pg_ash",
    "pg_mon",
    "pg_timeit",
    "pg_typescript",
    "pgzint",
    "mysqlcompat",
    "spat",
    "postgresql_anonymizer",
    "pg_monetdb",
    "pg_strom",
}

QUARANTINE_REASONS = {
    "pg_strom": "legacy 3.5 PostgreSQL 14 compatibility port",
}

SUPERSEDED_RECIPES = {
    "spock": "provided by pgedge",
    "lolor": "provided by pgedge",
    "snowflake": "provided by pgedge",
    "pg_tde": "provided by pgtde",
}

EXTERNAL_DEPENDENCIES = [
    {
        "package": "apache-arrow",
        "version": "25.0.1",
        "release_policy": "use upstream repository closure; do not fabricate unsupported D12/U26 packages",
        "status": "external_dependency",
    },
    {
        "package": "groonga",
        "version": "16.1.0",
        "release_policy": "use upstream repository closure",
        "status": "external_dependency",
    },
]

# PGDG catalog rows intentionally omit Pigsty source provenance.  These
# allowlisted gap recipes nevertheless have explicit immutable build inputs in
# their current spec/Makefile, recorded here so gap jobs cannot run with an
# empty source field.
SOURCE_OVERRIDES = {
    ("rpm", "pg_auto_failover_$v"): ["pg_auto_failover-2.2.tar.gz"],
    ("rpm", "pgl_ddl_deploy_$v"): ["pgl_ddl_deploy-2.2.1.tar.gz"],
    ("deb", "postgresql-$v-pgl-ddl-deploy"): ["pgl_ddl_deploy-2.2.1.tar.gz"],
    ("rpm", "pgmemcache_$v"): ["pgmemcache-2.3.0.tar.gz"],
}

DEB_SUPPORT_PRIMARY = {
    "graphblas": "libgraphblas10",
    "lagraph": "liblagraph1",
    "inchi": "libinchi1.07",
    "antlr4_runtime413": "libantlr4-runtime413",
}

# These recipes produce a distinct source tree/control file (and, for AGE,
# a distinct upstream version) for each PostgreSQL major.  Keep them as one-PG
# jobs so the build target and artifact guard can validate an exact package
# set rather than trusting the final control file from a multi-target loop.
DEB_SINGLE_PG_RECIPES = {"age", "babelfish", "citus", "ivorysql", "orioledb", "pgedge", "pgtde", "pg_duckdb"}


def run_text(argv: list[str], cwd: pathlib.Path | None = None) -> str:
    return subprocess.check_output(argv, cwd=cwd, text=True).strip()


def run_bytes(argv: list[str], cwd: pathlib.Path | None = None) -> bytes:
    return subprocess.check_output(argv, cwd=cwd)


def git_head(repo: pathlib.Path) -> str:
    return run_text(["git", "rev-parse", "HEAD"], repo)


def git_status(repo: pathlib.Path) -> str:
    return run_text(["git", "status", "--porcelain=v1", "--untracked-files=all"], repo)


def psql_cmd(*extra_args: str) -> list[str]:
    pgurl = os.environ.get("PGURL", "").strip()
    return ["psql", "-X", "-d", pgurl or "pgext", *extra_args]


def load_catalog_db_export() -> tuple[bytes, str]:
    export = run_bytes(
        psql_cmd(
            "-q",
            "-c",
            "COPY (SELECT * FROM pgext.extension ORDER BY id) TO STDOUT WITH (FORMAT csv, HEADER true)",
        )
    )
    snapshot_at = run_text(psql_cmd("-A", "-t", "-c", "select clock_timestamp()"))
    return export, snapshot_at


def parse_pg_array(value: str) -> list[int]:
    if not value:
        return []
    result = []
    for token in value.strip("{}").split(","):
        if token and token.isdigit() and PG_MIN <= int(token) <= PG_MAX:
            result.append(int(token))
    return sorted(set(result))


def stable_mobility_release(version: str) -> tuple[int, int, int] | None:
    """Recognize released MobilityDB versions, retaining prerelease markers."""
    match = re.fullmatch(
        r"(?:\d+:)?(\d+)\.(\d+)\.(\d+)(?:\+(?:dfsg|ds)\d*)?(?:-\d[\w.+~]*)?",
        version,
    )
    if not match or re.search(r"alpha|beta|rc|pre|dev", version, re.IGNORECASE):
        return None
    return tuple(int(part) for part in match.groups())


def pgdg_build_reasons(
    fmt: str,
    rows: list[dict[str, str]],
    platform: str,
    pg: int,
    available: dict[tuple[str, str, str, int], set[str]],
) -> tuple[str, ...]:
    """Select package supplements using the members declared for this PG."""
    if platform not in (RPM_PLATFORMS if fmt == "rpm" else DEB_PLATFORMS):
        return ()
    if platform.startswith("el8.") and pg >= 19:
        return ()
    expected = [
        row for row in rows
        if pg in parse_pg_array(row.get(f"{fmt}_pg", ""))
        and pg in parse_pg_array(row.get("pg_ver", ""))
    ]
    if not expected:
        return ()
    if fmt == "rpm" and all(row["pkg"] == "pg_strom" for row in expected):
        if platform not in {"el9.x86_64", "el10.x86_64"} or not 15 <= pg <= 19:
            return ()
    # The curated overall repo label does not replace format-specific ownership.
    if any(row.get(f"{fmt}_repo") != "PGDG" for row in expected):
        return ("format_primary",)

    reasons: set[str] = set()
    for row in expected:
        versions = available.get((fmt, row["pkg"], platform, pg), set())
        if not versions:
            reasons.add(f"missing_package:{row['pkg']}")
            continue
        if fmt != "deb" or row["pkg"] != "mobilitydb":
            continue
        released = [stable_mobility_release(version) for version in versions]
        # Reviewed PGDG MobilityDB 1.2 packages omit DataGen; 1.3 includes it.
        if row["name"] == "mobilitydb_datagen" and not any(
            version is not None and version >= (1, 3, 0) for version in released
        ):
            reasons.add("missing_companion:mobilitydb_datagen")
        # Only the existing DEB PG18 security supplement is retained.  This
        # ends when any released PGDG fixed package is available, including
        # when older vulnerable packages remain in the same repository.
        # https://github.com/MobilityDB/MobilityDB/releases/tag/v1.3.1
        if pg == 18 and (1, 3, 0) in released and not any(
            version is not None and version >= (1, 3, 1) for version in released
        ):
            reasons.add("security:CVE-2026-102639")
    return tuple(sorted(reasons))


def supplement_origin(side_repo: str, reasons: tuple[str, ...]) -> str:
    if side_repo != "PGDG":
        return "catalog_pigsty"
    if any(reason.startswith("security:") for reason in reasons):
        return "catalog_pgdg_security_supplement"
    return "catalog_pgdg_gap"


def load_pgdg_state() -> tuple[dict[tuple[str, str, str, int], set[str]], dict[str, str]]:
    # pkg contains lead-package rows, not a payload inventory of every member.
    # Keep package-level, format-specific coverage and raw versions.  Prove
    # ownership against bin/repository rather than the matrix's winning org.
    query = (
        "select distinct r.type,p.pkg,p.os,p.pg,b.ver "
        "from pgext.pkg p "
        "join pgext.bin b on b.pg=p.pg and b.os=p.os and b.name=p.name "
        "join pgext.repository r on r.id=b.repo "
        "where r.org='pgdg' and p.state='AVAIL'"
    )
    output = run_text(psql_cmd("-A", "-t", "-F", "|", "-c", query))
    available: dict[tuple[str, str, str, int], set[str]] = collections.defaultdict(set)
    for line in output.splitlines():
        if line:
            fmt, package, os_name, pg, version = line.split("|")
            available[(fmt, package, os_name, int(pg))].add(version)
    stamp_query = (
        "select type||'.'||org,min(update_at)::text||'/'||max(update_at)::text "
        "from pgext.repository join pgext.repo_data using(id) "
        "group by type,org order by type,org"
    )
    stamp_output = run_text(psql_cmd("-A", "-t", "-F", "|", "-c", stamp_query))
    stamps = dict(line.split("|", 1) for line in stamp_output.splitlines() if line)
    return dict(available), stamps


def recipe_inventory(fmt: str, rpm_repo: pathlib.Path, deb_repo: pathlib.Path) -> set[str]:
    if fmt == "rpm":
        return {path.stem for path in (rpm_repo / "rpmbuild/SPECS").glob("*.spec")}
    return {
        path.name
        for path in (deb_repo / "debbuild").iterdir()
        if path.is_dir() and (path / "Makefile").is_file()
    }


def recipe_path(fmt: str, recipe: str) -> str:
    if fmt == "rpm":
        return f"rpmbuild/SPECS/{recipe}.spec"
    return f"debbuild/{recipe}"


def map_recipe(fmt: str, template: str, rows: list[dict[str, str]], inventory: set[str]) -> tuple[str | None, str]:
    if template in ALIASES[fmt]:
        recipe = ALIASES[fmt][template]
        return (recipe if recipe in inventory else None, "explicit_alias")

    candidates: list[str] = []
    preferred = sorted(
        rows,
        key=lambda row: (
            row.get("lead", "") != "t",
            row.get("lead_ext", "") != row.get("name", ""),
            int(row["id"]),
        ),
    )
    for row in preferred:
        candidates.extend([row.get("pkg", ""), row.get("lead_ext", ""), row.get("name", "")])
    base = template.replace("$v", "").rstrip("_-")
    candidates.extend([base, base.replace("-", "_"), base.replace("_", "-")])
    for candidate in dict.fromkeys(item for item in candidates if item):
        if candidate in inventory:
            return candidate, "catalog_identity"
    return None, "unmatched"


def is_noarch(fmt: str, recipe: str, rpm_repo: pathlib.Path, deb_repo: pathlib.Path) -> bool:
    if fmt == "rpm":
        text = (rpm_repo / recipe_path(fmt, recipe)).read_text(errors="replace")
        return re.search(r"(?mi)^\s*BuildArch:\s*noarch\s*$", text) is not None

    root = deb_repo / recipe_path(fmt, recipe) / "debian"
    controls = list(root.glob("control*")) if root.is_dir() else []
    arch_values: list[str] = []
    for path in controls:
        if not path.is_file():
            continue
        arch_values.extend(
            match.group(1).strip().lower()
            for match in re.finditer(r"(?mi)^Architecture:\s*(\S+)", path.read_text(errors="replace"))
        )
    return bool(arch_values) and set(arch_values) == {"all"}


@functools.lru_cache(maxsize=None)
def recipe_text(path: pathlib.Path) -> str:
    return path.read_text() if path.is_file() else ""


def recipe_majors(fmt: str, root: pathlib.Path, recipe: str, os_name: str) -> set[int] | None:
    """Read literal build targets without evaluating any Make functions."""
    if fmt == "deb":
        raw = recipe_text(root / recipe / "debian" / "pgversions").strip()
    else:
        spec = recipe_text(root / "SPECS" / f"{recipe}.spec")
        el = os_name.removeprefix("el")
        guard = re.search(r"(?m)^%if 0%\{\?rhel\} && 0%\{\?rhel\} < (\d+)\s*\n%\{error:", spec)
        if guard and int(el) < int(guard[1]):
            return set()
        line = re.search(rf"(?m)^\s*\./build {re.escape(recipe)} (?:debug )?([^\n]+)", recipe_text(root / "Makefile"))
        if not line:
            return None
        raw = re.sub(r"\$\(if \$\(filter ([\d ]+),\$\(shell rpm -E (?:%rhel|'%\{\?rhel\}')\)\),([\d ]+)\)",
                     lambda match: match[2] if el in match[1].split() else "", line[1].partition("#")[0]).strip()
    return {int(n) for n in raw.split()} if re.fullmatch(r"\d+(?:\s+\d+)*", raw) else None


def kernel_version(fmt: str, root: pathlib.Path, recipe: str, pg: int, platform: str) -> str:
    """Read the pinned minor from the native recipe, including pgtde's EL override."""
    if fmt == "rpm":
        spec = recipe_text(root / "SPECS" / f"{recipe}.spec")
        override = re.compile(
            r"(?m)^%if 0%\{\?rhel\} == (\d+) && 0%\{\?pgmajorversion\} == (\d+)\s*\n"
            r"%global pgversion ([0-9.]+)[ \t]*$"
        )
        for el, major, version in override.findall(spec):
            if platform.partition(".")[0] == f"el{el}" and major == str(pg) and version.startswith(f"{pg}."):
                return version
        versions = re.findall(r"(?m)^%global pgversion ([0-9.]+)[ \t]*$", override.sub("", spec))
    else:
        versions = re.findall(r"(?m)^PG_VERSION[ \t]*[?:]?=[ \t]*([0-9.]+)[ \t]*$",
                              recipe_text(root / recipe / "versions.mk"))
    matches = [v for v in versions if re.fullmatch(rf"{pg}\.\d+", v)]
    if len(matches) != 1:
        raise ValueError(f"expected one {fmt} {recipe} PG{pg} version for {platform}, found {matches}")
    return matches[0]


def source_list(
    fmt: str,
    template: str,
    recipe: str,
    rows: list[dict[str, str]],
    pg_versions: list[int],
    platform: str,
    source_root: pathlib.Path,
    recipe_root: pathlib.Path,
) -> tuple[list[str], list[str]]:
    raw_values = sorted({row["source"].strip() for row in rows if row["source"].strip()})
    conflicts = raw_values if len(raw_values) > 1 else []

    declared = list(dict.fromkeys(name for value in raw_values for name in value.split()))
    if recipe in {"pgtde", "babelfish", "orioledb"}:
        path = recipe_root / "SPECS" / f"{recipe}.spec" if fmt == "rpm" else recipe_root / recipe / "Makefile"
        if re.search(r"(?m)^[ \t]*(?:Source[0-9]*:[ \t]+pg-sources\.json|include[ \t]+\.\./kernels/kernel\.mk)[ \t]*$",
                     recipe_text(path)):
            raise ValueError(f"{recipe} uses a split kernel recipe. Use the native bundle target or published recipes")
    # These DEBs each consume a single literal archive. The catalog also
    # records RPM inputs or the archive for the last published binary.
    if fmt == "deb" and recipe in {"first_last_agg", "pg_similarity", "pg_vectorsearch", "pgrdf"}:
        makefile = recipe_text(recipe_root / recipe / "Makefile")
        archive = re.search(r"(?m)^TARBALL\s*:=\s*([\w.+~-]+\.tar\.(?:gz|xz|bz2))\s*$", makefile)
        if not archive:
            raise ValueError(f"cannot resolve {recipe} source archive from its Makefile")
        return [archive[1]], conflicts
    if fmt == "rpm" and recipe == "pgrdf":
        spec = recipe_text(recipe_root / "SPECS" / "pgrdf.spec")
        version = re.search(r"(?m)^Version:\s*(\d+(?:\.\d+)*)\s*$", spec)
        if not version or not re.search(r"(?m)^Source0:\s*%\{sname\}-%\{version\}\.tar\.gz\s*$", spec):
            raise ValueError("cannot resolve pgrdf Source0 from its spec")
        return [f"pgrdf-{version[1]}.tar.gz"], conflicts
    if recipe == "pg_strom_6":
        versions = json.loads(rows[0].get("extra") or "{}")["package_versions"]
        return list(dict.fromkeys(f"pg_strom-{versions[str(pg)]}.0.tar.gz" for pg in pg_versions)), conflicts
    if recipe == "citus":
        versions = json.loads(rows[0].get("extra") or "{}").get("package_versions", {})
        if versions:
            return list(dict.fromkeys(f"citus-{versions[str(pg)]}.tar.gz" for pg in pg_versions)), conflicts
    if recipe == "age":
        sources = []
        if 17 in pg_versions and fmt == "deb":
            sources.append("age-1.7.0.tar.gz")
        if 18 in pg_versions:
            sources.append("age-PG18-v1.8.0-rc0.tar.gz")
        return sources, conflicts
    if recipe == "babelfish":
        return [name for pg in pg_versions for name in declared if name.startswith(f"babelfish-{pg}-")], conflicts
    if recipe == "orioledb":
        return [name for name in declared if name.startswith("orioledb-") or
                any(name.startswith(f"postgres-patches{pg}_") for pg in pg_versions)], conflicts
    if recipe == "pg_net":
        legacy = platform.startswith(("el8.", "el9.")) if fmt == "rpm" else platform.startswith("u22.")
        return ["pg_net-0.9.2.tar.gz" if legacy else "pg_net-0.20.5.tar.gz"], conflicts
    if recipe == "pgtde":
        sources = []
        for pg in pg_versions:
            version = kernel_version(fmt, recipe_root, recipe, pg, platform)
            manifests = [s for s in declared if re.fullmatch(
                rf"pgtde-{re.escape(version)}(?:-[\w.~-]+)?\.sources\.sha256", s)]
            if len(manifests) != 1:
                raise ValueError(f"expected one pgtde PG{pg} checksum manifest, found {manifests}")
            checksum = manifests[0]
            sources.append(checksum)
            path = source_root / checksum
            if path.is_file():
                for line in path.read_text().splitlines():
                    digest, name = line.split(maxsplit=1)
                    if not re.fullmatch(r"[0-9a-f]{64}", digest) or name not in declared:
                        raise ValueError(f"unexpected source in {checksum}: {name}")
                    sources.append(name)
        sources.extend(["pgtde-pg-config", "pgtde-sfcgal-config"])
        return list(dict.fromkeys(sources)), conflicts
    if recipe == "rdkit":
        if fmt == "rpm" or not platform.startswith(("d12.", "u22.")):
            return [s for s in declared if not s.startswith("rdkit_")], conflicts
        suite = "pgdg120" if platform.startswith("d12.") else "pgdg22.04"
        return [s for s in declared if s.endswith(".orig.tar.xz") or suite in s], conflicts
    if (fmt, template) in SOURCE_OVERRIDES:
        return list(SOURCE_OVERRIDES[(fmt, template)]), conflicts
    if template == "pgedge-$v":
        sources = [f"postgresql-{kernel_version(fmt, recipe_root, recipe, pg, platform)}.tar.gz"
                   for pg in pg_versions]
        # Each bundled extension owns its own source archive.
        return sources + declared, []
    if template in {"omnigres_$v", "postgresql-$v-omnigres"}:
        return ["omnigres-20260212.tar.gz"], conflicts

    preferred = sorted(
        rows,
        key=lambda row: (
            row.get("lead", "") != "t",
            row.get("lead_ext", "") != row.get("name", ""),
            int(row["id"]),
        ),
    )
    chosen = next((row["source"].strip() for row in preferred if row["source"].strip()), "")
    return chosen.split() if chosen else [], conflicts


def dependency_group(recipe: str) -> str:
    groups = {
        "graphblas": "graphblas",
        "lagraph": "graphblas",
        "onesparse": "graphblas",
        "scws": "zhparser",
        "zhparser": "zhparser",
        "libfq": "libfq",
        "firebird_fdw": "libfq",
        "pgactive": "libpgfeutils",
        "pgsodium-libsodium": "pgsodium",
        "pgsodium": "pgsodium",
        "inchi": "rdkit",
        "rdkit": "rdkit",
        "antlr4-runtime413": "babelfish",
        "antlr4_runtime413": "babelfish",
        "babelfish": "babelfish",
        "zlog": "polarstore",
        "polarstore": "polarstore",
    }
    if recipe.startswith("libpgfeutils"):
        return "libpgfeutils"
    return groups.get(recipe, recipe)


def build_target(fmt: str, recipe: str, pg_versions: list[int]) -> str:
    if fmt != "deb":
        return "-"
    if recipe == "age":
        return ",".join([*(f"build{pg}" for pg in pg_versions), "move"])
    if recipe == "babelfish":
        return ",".join(f"build{pg}" for pg in pg_versions)
    if recipe == "pg_duckdb":
        return ",".join(f"build{pg}" for pg in pg_versions)
    if recipe == "orioledb":
        return ",".join(f"orioledb-{pg}" for pg in pg_versions)
    if recipe in {"pgtde", "ivorysql"}:
        return ",".join(f"{recipe}-{pg}" for pg in pg_versions)
    if recipe == "citus":
        return ",".join([*(f"build{pg}" for pg in pg_versions), "move"])
    if recipe == "pgedge":
        return ",".join(f"pgedge-{pg}" for pg in pg_versions)
    return "-"


def classify(recipe: str, rows: list[dict[str, str]], noarch: bool, pgdg_gap: bool) -> str:
    # Required collision priority: kernel/tools > support > heavy > PGDG-gap >
    # Rust > noarch > standard.
    if recipe in KERNEL_RECIPES:
        return "kernel_tools"
    if recipe in SUPPORT_RECIPES:
        return "support"
    if recipe in HEAVY_RECIPES or any(row.get("lang") == "C++" for row in rows):
        return "heavy"
    # pg_statviz gap artifacts are pure SQL and byte-identical across
    # architectures; canonical noarch/all dedupe takes precedence for it.
    if recipe == "pg_statviz" and noarch:
        return "noarch"
    if pgdg_gap:
        return "pgdg_gap"
    if any(row.get("lang") == "Rust" or '"pgrx"' in row.get("extra", "") for row in rows):
        return "rust"
    if noarch:
        return "noarch"
    return "standard"


def batch_for(build_class: str, recipe: str) -> tuple[str, str]:
    if build_class == "support":
        return "B10", "explicit dependency order inside dependency_group"
    if build_class == "noarch":
        return "B20", "canonical aarch64 builder only"
    if build_class == "standard":
        shard = int(hashlib.sha256(recipe.encode()).hexdigest(), 16) % 2
        return ("B30" if shard == 0 else "B31"), "sha256(recipe UTF-8) mod 2"
    if build_class == "rust":
        return "B40", "rust/pgrx"
    if build_class == "pgdg_gap":
        return "B50", "PGDG metadata gap"
    if build_class == "heavy":
        return "B60", "heavy C/C++"
    return "B70", "kernel/tools"


def debug_policy(fmt: str, recipe: str, noarch: bool) -> str:
    if recipe == "libduckdb":
        if fmt == "rpm":
            return "required:non-empty-debuginfo; debugsource=N/A:upstream-prebuilt-no-source"
        return "N/A:upstream-prebuilt; dh_strip --no-automatic-dbgsym"
    if noarch or (fmt == "deb" and recipe in {"pgsodium-libsodium", "polarstore"}):
        return "N/A:no-native-ELF"
    if fmt == "rpm":
        return "required:non-empty-debuginfo+debugsource"
    return "required:non-empty-dbgsym"


def pinned_package_version(fmt: str, root: pathlib.Path, recipe: str, archive: str) -> str | None:
    """Use an unambiguous native package version corroborated by the primary source."""
    if fmt == "rpm":
        spec = recipe_text(root / "SPECS" / f"{recipe}.spec")
        versions = re.findall(r"(?mi)^Version:[ \t]*(\S+)[ \t]*$", spec)
        if len(versions) != 1:
            return None
        version = versions[0]
    else:
        changelog = recipe_text(root / recipe / "debian" / "changelog")
        match = re.match(r"\S+ \((\d+(?:\.\d+)*)-\d+PGSTY\)", changelog)
        if not match:
            return None
        version = match[1]
    if not re.fullmatch(r"\d+(?:\.\d+)*", version):
        return None
    if archive in {f"{recipe}-{version}.tar.gz", f"{recipe}-{version}-0.tar.gz"}:
        return version
    return None


def release_policy(
    fmt: str,
    recipe: str,
    platform: str,
    rows: list[dict[str, str]],
    pgdg_gap: bool,
    supplement_reasons: tuple[str, ...] = (),
    *,
    recipe_root: pathlib.Path | None = None,
    primary_source: str = "",
) -> str:
    if recipe == "pg_strom_6":
        return "PGDG-gap only; PG15–16 version=6.1; PG17–19 version=6.2; current release must end PGSTY"
    if recipe == "pg_net":
        if fmt == "deb" and platform.startswith("u22."):
            return "legacy 0.9.2-2PGSTY for Jammy"
        if fmt == "deb":
            return "current 0.20.5-2PGSTY"
        if platform.startswith(("el8.", "el9.")):
            return "legacy 0.9.2 with monotonic PGSTY release"
        return "current 0.20.5 with monotonic PGSTY release"
    if recipe == "rdkit":
        if fmt == "rpm":
            return "202603.6-1PGSTY on EL9/EL10; excluded on EL8"
        if platform.startswith(("d12.", "u22.")):
            return "legacy 202303.3 cartridge gap for PG17-18"
        return "202603.6-1PGSTY on Resolute PG15-17"
    versions = sorted({row.get(f"{fmt}_ver", "") for row in rows if row.get(f"{fmt}_ver", "")})
    # The catalog tracks published binaries, which can lag a staged PGSTY recipe.
    if (recipe_root and primary_source and not pgdg_gap and len(versions) == 1
            and all(row.get("source", "").split()[:1] == [primary_source] for row in rows)):
        pinned = pinned_package_version(fmt, recipe_root, recipe, primary_source)
        if pinned:
            versions = [pinned]
    prefix = "PGDG-gap only; " if pgdg_gap else ""
    if any(reason.startswith("security:") for reason in supplement_reasons):
        prefix = (
            "PGDG security supplement only: MobilityDB DEB PG18 CVE-2026-102639; "
            "ends when PGDG stable >=1.3.1 is available; "
        )
    return prefix + "version=" + ",".join(versions or ["recipe-defined"]) + "; current release must end PGSTY"


def sha256_file(path: pathlib.Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


CSV_FIELDS = [
    "format",
    "platform",
    "arch",
    "package",
    "recipe",
    "pg_versions",
    "build_class",
    "batch",
    "source",
    "source_sha256",
    "source_provenance",
    "repo_sha",
    "dependency_group",
    "release_policy",
    "debug_policy",
    "artifact_guard",
    "artifact_package_template",
    "job_kind",
    "build_target",
    "status",
    "origin",
    "supplement_reasons",
    "catalog_extensions",
    "mapping",
    "shard_policy",
]


def _schedule_extension_jobs(
    fmt: str,
    platforms: list[str],
    catalog: list[dict[str, str]],
    inventory: set[str],
    pgdg_available: dict[tuple[str, str, str, int], set[str]],
    repo_sha: dict[str, str],
    args: argparse.Namespace,
    manifests: list[dict[str, Any]],
    unmatched: list[dict[str, Any]],
    alias_records: list[dict[str, Any]],
    source_conflicts: list[dict[str, Any]],
    referenced_recipes: dict[str, set[str]],
    catalog_recipes: dict[str, set[str]],
    pgdg_covered_recipes: dict[str, set[str]],
    rule_effects: collections.Counter[str],
) -> None:
    recipe_root = (args.rpm_repo if fmt == "rpm" else args.deb_repo) / f"{fmt}build"
    for side_repo in ("PIGSTY", "PGDG"):
        groups: dict[str, list[dict[str, str]]] = collections.defaultdict(list)
        for row in catalog:
            if row[f"{fmt}_repo"] == side_repo and row[f"{fmt}_pkg"]:
                groups[row[f"{fmt}_pkg"]].append(row)

        for template, rows in sorted(groups.items()):
            pg_versions = sorted(set().union(*(parse_pg_array(row[f"{fmt}_pg"]) for row in rows)))
            os_exclude: set[str] = set()
            for row in rows:
                os_exclude.update(json.loads(row.get("extra") or "{}").get("os_exclude", []))
            pgdg_gap = side_repo == "PGDG"

            recipe, mapping_kind = map_recipe(fmt, template, rows, inventory)
            if "$v" in template and not pg_versions:
                if recipe is not None:
                    catalog_recipes[fmt].add(recipe)
                rule_effects[f"{fmt}:no_active_pg_packages_removed"] += 1
                continue
            if recipe is None:
                has_gap = side_repo == "PIGSTY" or any(
                    platform not in os_exclude
                    and any(pgdg_build_reasons(fmt, rows, platform, pg, pgdg_available) for pg in pg_versions)
                    for platform in platforms
                )
                if has_gap:
                    unmatched.append(
                        {
                            "format": fmt,
                            "package": template,
                            "catalog_repo": side_repo,
                            "catalog_extensions": sorted(row["name"] for row in rows),
                            "reason": f"{side_repo} package has a build coordinate but no active spec/recipe or explicit alias",
                        }
                    )
                continue

            catalog_recipes[fmt].add(recipe)
            if mapping_kind == "explicit_alias":
                alias_records.append(
                    {
                        "format": fmt,
                        "package": template,
                        "recipe": recipe,
                        "extensions": sorted(row["name"] for row in rows),
                        "note": ALIAS_NOTES.get(template, "explicit product alias"),
                    }
                )

            noarch = is_noarch(fmt, recipe, args.rpm_repo, args.deb_repo)
            jobs_before = len(manifests)
            names = {row["name"] for row in rows}
            for platform in platforms:
                if platform in os_exclude:
                    rule_effects[f"{fmt}:os_exclude_jobs"] += 1
                    rule_effects[f"{fmt}:os_exclude_pg_abi"] += len(pg_versions)
                    continue
                selected_pg = [pg for pg in pg_versions if recipe == "ivorysql" or not (platform.startswith("el8.") and pg >= 19)]
                supported = recipe_majors(fmt, recipe_root, recipe, platform.split(".")[0])
                if supported is not None:
                    before = len(selected_pg)
                    selected_pg = [pg for pg in selected_pg if pg in supported]
                    rule_effects[f"{fmt}:native_recipe_pg_abi_removed"] += before - len(selected_pg)

                if recipe == "rdkit" and side_repo == "PIGSTY":
                    if fmt == "rpm":
                        if platform.startswith("el8."):
                            rule_effects["rpm:rdkit_platform_jobs_removed"] += 1
                            rule_effects["rpm:rdkit_pg_abi_removed"] += len(selected_pg)
                            continue
                        selected_pg = [pg for pg in selected_pg if 15 <= pg <= 18]
                    else:
                        if platform.startswith(("d13.", "u24.")):
                            rule_effects["deb:rdkit_pgdg_platform_jobs_removed"] += 1
                            rule_effects["deb:rdkit_pgdg_pg_abi_removed"] += len(selected_pg)
                            continue
                        supported_pg = [17, 18] if platform.startswith(("d12.", "u22.")) else [15, 16, 17]
                        selected_pg = [pg for pg in selected_pg if pg in supported_pg]

                if pgdg_gap:
                    before = len(selected_pg)
                    selected_pg = [pg for pg in selected_pg if pgdg_build_reasons(fmt, rows, platform, pg, pgdg_available)]
                    rule_effects[f"{fmt}:pgdg_covered_pg_abi_removed"] += before - len(selected_pg)
                if pg_versions and not selected_pg:
                    rule_effects[f"{fmt}:empty_after_policy_jobs_removed"] += 1
                    continue
                if noarch and platform.endswith(".x86_64"):
                    rule_effects[f"{fmt}:canonical_noarch_jobs_removed"] += 1
                    rule_effects[f"{fmt}:canonical_noarch_pg_abi_removed"] += len(selected_pg)
                    continue

                pg_slices = (
                    [[pg] for pg in selected_pg]
                    if fmt == "deb" and recipe in DEB_SINGLE_PG_RECIPES
                    else [selected_pg]
                )
                for job_pg in pg_slices:
                    supplement_reasons = tuple(sorted({
                        reason
                        for pg in job_pg
                        for reason in pgdg_build_reasons(fmt, rows, platform, pg, pgdg_available)
                    })) if pgdg_gap else ()
                    sources, conflicts = source_list(fmt, template, recipe, rows, job_pg, platform, args.source_root, recipe_root)
                    if conflicts:
                        conflict_record = {
                            "format": fmt,
                            "package": template,
                            "recipe": recipe,
                            "pg_versions": job_pg,
                            "catalog_sources": conflicts,
                            "selected_sources": sources,
                        }
                        if conflict_record not in source_conflicts:
                            source_conflicts.append(conflict_record)
                        if template in {"omnigres_$v", "postgresql-$v-omnigres"}:
                            blocker = {
                                "format": fmt,
                                "package": template,
                                "catalog_repo": side_repo,
                                "catalog_extensions": sorted(row["name"] for row in rows),
                                "reason": "Omnigres catalog rows select multiple source archives",
                            }
                            if blocker not in unmatched:
                                unmatched.append(blocker)
                    build_class = classify(recipe, rows, noarch, pgdg_gap)
                    batch, shard_policy = batch_for(build_class, recipe)
                    manifests.append(
                        {
                            "format": fmt,
                            "platform": platform,
                            "arch": platform.split(".", 1)[1],
                            "package": template,
                            "recipe": recipe_path(fmt, recipe),
                            "pg_versions": job_pg,
                            "build_class": build_class,
                            "batch": batch,
                            "source": sources,
                            "source_sha256": {},
                            "source_provenance": {},
                            "repo_sha": repo_sha[fmt],
                            "dependency_group": dependency_group(recipe),
                            "release_policy": release_policy(
                                fmt, recipe, platform, rows, pgdg_gap, supplement_reasons,
                                recipe_root=recipe_root, primary_source=sources[0] if sources else "",
                            ),
                            "debug_policy": debug_policy(fmt, recipe, noarch),
                            "artifact_guard": (
                                "bin/verify-extension-job.sh run"
                                if fmt == "deb"
                                else ("bin/verify-rpm-extension-job.sh" if recipe in RPM_MAIN_BITCODE_RECIPES else "")
                            ),
                            "artifact_package_template": template,
                            "job_kind": "extension",
                            "build_target": build_target(fmt, recipe, job_pg),
                            "status": "pending_gate",
                            "origin": supplement_origin(side_repo, supplement_reasons),
                            "supplement_reasons": list(supplement_reasons),
                            "catalog_extensions": sorted(names),
                            "mapping": mapping_kind,
                            "os_exclude": sorted(os_exclude),
                            "shard_policy": shard_policy,
                        }
                    )

            if len(manifests) > jobs_before:
                referenced_recipes[fmt].add(recipe)
            elif side_repo == "PGDG":
                pgdg_covered_recipes[fmt].add(recipe)


def _schedule_support_jobs(
    fmt: str,
    platforms: list[str],
    inventory: set[str],
    repo_sha: dict[str, str],
    manifests: list[dict[str, Any]],
    unmatched: list[dict[str, Any]],
    referenced_recipes: dict[str, set[str]],
    catalog_recipes: dict[str, set[str]],
    rule_effects: collections.Counter[str],
) -> None:
    for package, recipe, pgs, sources, allowed_platforms, dep_group in SUPPORT[fmt]:
        if recipe in catalog_recipes[fmt]:
            continue
        if recipe not in inventory:
            unmatched.append(
                {
                    "format": fmt,
                    "package": package,
                    "catalog_repo": "explicit_B10",
                    "catalog_extensions": [],
                    "reason": "explicit B10 support recipe missing",
                }
            )
            continue
        referenced_recipes[fmt].add(recipe)
        for platform in platforms:
            if allowed_platforms is not None and platform not in allowed_platforms:
                continue
            job_sources = list(sources)
            if recipe == "libduckdb":
                asset_suffix = "-arm64.tar.gz" if platform.endswith(".aarch64") else "-amd64.tar.gz"
                job_sources = [source for source in sources if source.endswith(asset_suffix)]
                if len(job_sources) != 1:
                    raise RuntimeError(f"libduckdb source mapping failed for {platform}: {job_sources}")
            rule_effects[f"{fmt}:explicit_support_jobs_added"] += 1
            rule_effects[f"{fmt}:explicit_support_pg_abi_added"] += len(pgs)
            manifests.append(
                {
                    "format": fmt,
                    "platform": platform,
                    "arch": platform.split(".", 1)[1],
                    "package": package,
                    "recipe": recipe_path(fmt, recipe),
                    "pg_versions": pgs,
                    "build_class": "support",
                    "batch": "B10",
                    "source": job_sources,
                    "source_sha256": {},
                    "source_provenance": {},
                    "repo_sha": repo_sha[fmt],
                    "dependency_group": dep_group,
                    "release_policy": "explicit B10 support; current release must end PGSTY",
                    "debug_policy": debug_policy(fmt, recipe, noarch=False),
                    "artifact_guard": "bin/verify-extension-job.sh run" if fmt == "deb" else "",
                    "artifact_package_template": DEB_SUPPORT_PRIMARY.get(recipe, package) if fmt == "deb" else package,
                    "job_kind": "support",
                    "build_target": "-",
                    "status": "pending_gate",
                    "origin": "explicit_support",
                    "supplement_reasons": [],
                    "catalog_extensions": [],
                    "mapping": "explicit_B10_allowlist",
                    "os_exclude": [],
                    "shard_policy": "dependency ordered",
                }
            )


def _attach_source_hashes(
    manifests: list[dict[str, Any]],
    source_root: pathlib.Path,
) -> tuple[dict[str, str | None], dict[str, str]]:
    selected_sources = sorted({source for row in manifests for source in row["source"]})
    source_hashes: dict[str, str | None] = {}
    source_provenance: dict[str, str] = {}
    for source in selected_sources:
        path = source_root / source
        source_hashes[source] = sha256_file(path) if path.is_file() else None
        source_provenance[source] = f"source-root:{source}"
    for row in manifests:
        row["source_sha256"] = {source: source_hashes[source] for source in row["source"]}
        row["source_provenance"] = {source: source_provenance[source] for source in row["source"]}
        if not row["source"]:
            row["status"] = "blocked_missing_source_field"
        elif any(source_hashes[source] is None for source in row["source"]):
            row["status"] = "blocked_missing_source_file"
    return source_hashes, source_provenance


def _classify_unreferenced_recipes(
    args: argparse.Namespace,
    referenced_recipes: dict[str, set[str]],
    catalog_recipes: dict[str, set[str]],
    pgdg_covered_recipes: dict[str, set[str]],
) -> dict[str, list[dict[str, str]]]:
    classifications: dict[str, list[dict[str, str]]] = {
        "pgdg_covered": [],
        "catalog_not_scheduled": [],
        "linux_owned": [],
        "explicit_exclude": [],
        "superseded": [],
        "explicit_quarantine": [],
        "unlisted_quarantine": [],
    }
    for fmt in ("rpm", "deb"):
        inventory = recipe_inventory(fmt, args.rpm_repo, args.deb_repo)
        for recipe in sorted(inventory - referenced_recipes[fmt]):
            item = {"format": fmt, "recipe": recipe_path(fmt, recipe)}
            if recipe in pgdg_covered_recipes[fmt]:
                item["reason"] = "refreshed PGDG metadata covers every declared coordinate"
                classifications["pgdg_covered"].append(item)
            elif recipe in catalog_recipes[fmt]:
                item["reason"] = "catalog mapping exists but all coordinates were removed by explicit platform/PG policy"
                classifications["catalog_not_scheduled"].append(item)
            elif recipe in LINUX_OWNED:
                classifications["linux_owned"].append(item)
            elif recipe in EXPLICIT_EXCLUDE:
                classifications["explicit_exclude"].append(item)
            elif recipe in SUPERSEDED_RECIPES:
                item["reason"] = SUPERSEDED_RECIPES[recipe]
                classifications["superseded"].append(item)
            elif recipe in EXPLICIT_QUARANTINE:
                if recipe in QUARANTINE_REASONS:
                    item["reason"] = QUARANTINE_REASONS[recipe]
                classifications["explicit_quarantine"].append(item)
            else:
                item["reason"] = "active recipe/spec has no catalog package-template or explicit B10 product mapping"
                classifications["unlisted_quarantine"].append(item)
    return classifications


def _write_manifest_outputs(
    output: pathlib.Path,
    manifests: list[dict[str, Any]],
    source_hashes: dict[str, str | None],
    source_provenance: dict[str, str],
) -> None:
    with (output / "build-manifest.jsonl").open("w") as stream:
        for row in manifests:
            stream.write(json.dumps(row, sort_keys=True, separators=(",", ":")) + "\n")

    with (output / "build-manifest.csv").open("w", newline="") as stream:
        writer = csv.DictWriter(stream, fieldnames=CSV_FIELDS)
        writer.writeheader()
        for row in manifests:
            flat = {key: row[key] for key in CSV_FIELDS}
            for key in ("pg_versions", "source", "catalog_extensions", "supplement_reasons"):
                flat[key] = " ".join(map(str, flat[key]))
            flat["source_sha256"] = " ".join(
                f"{source}={digest or 'MISSING'}" for source, digest in sorted(row["source_sha256"].items())
            )
            flat["source_provenance"] = " ".join(
                f"{source}={location}" for source, location in sorted(row["source_provenance"].items())
            )
            writer.writerow(flat)

    with (output / "source-sha256.tsv").open("w") as stream:
        stream.write("source\tsha256\tstatus\tprovenance\n")
        for source, digest in sorted(source_hashes.items()):
            stream.write(f"{source}\t{digest or ''}\t{'present' if digest else 'missing'}\t{source_provenance[source]}\n")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--run-id", required=True)
    parser.add_argument("--rpm-repo", type=pathlib.Path, default=pathlib.Path.home() / "pgsty/rpm")
    parser.add_argument("--deb-repo", type=pathlib.Path, default=pathlib.Path.home() / "pgsty/deb")
    parser.add_argument("--pgext-repo", type=pathlib.Path, default=pathlib.Path.home() / "pgsty/pgext")
    parser.add_argument("--source-root", type=pathlib.Path, default=pathlib.Path.home() / "pgsty/repo/ext/src")
    parser.add_argument("--output", type=pathlib.Path, required=True)
    args = parser.parse_args()

    args.output.mkdir(parents=True, exist_ok=True)
    catalog_path = args.pgext_repo / "db/extension.csv"
    catalog_bytes = catalog_path.read_bytes()
    catalog_csv_sha256 = hashlib.sha256(catalog_bytes).hexdigest()
    catalog_db_export, catalog_db_snapshot_at = load_catalog_db_export()
    catalog_db_sha256 = hashlib.sha256(catalog_db_export).hexdigest()
    catalog_matches_db = catalog_bytes == catalog_db_export
    pgext_status = git_status(args.pgext_repo)

    with catalog_path.open(newline="") as stream:
        catalog = [row for row in csv.DictReader(stream) if row["state"] == "available"]

    pgdg_available, repo_stamps = load_pgdg_state()
    repo_sha = {
        "rpm": git_head(args.rpm_repo),
        "deb": git_head(args.deb_repo),
        "pgext": git_head(args.pgext_repo),
    }
    manifests: list[dict[str, Any]] = []
    unmatched: list[dict[str, Any]] = []
    alias_records: list[dict[str, Any]] = []
    source_conflicts: list[dict[str, Any]] = []
    referenced_recipes: dict[str, set[str]] = {"rpm": set(), "deb": set()}
    catalog_recipes: dict[str, set[str]] = {"rpm": set(), "deb": set()}
    pgdg_covered_recipes: dict[str, set[str]] = {"rpm": set(), "deb": set()}
    rule_effects: collections.Counter[str] = collections.Counter()

    if not catalog_matches_db:
        unmatched.append(
            {
                "format": "catalog",
                "package": "pgext.extension",
                "catalog_repo": "PGEXT",
                "catalog_extensions": [],
                "reason": "db/extension.csv does not byte-match the ordered live pgext.extension export",
            }
        )

    for fmt, platforms in (("rpm", RPM_PLATFORMS), ("deb", DEB_PLATFORMS)):
        inventory = recipe_inventory(fmt, args.rpm_repo, args.deb_repo)
        _schedule_extension_jobs(
            fmt, platforms, catalog, inventory, pgdg_available, repo_sha, args,
            manifests, unmatched, alias_records, source_conflicts,
            referenced_recipes, catalog_recipes, pgdg_covered_recipes, rule_effects,
        )
        _schedule_support_jobs(
            fmt, platforms, inventory, repo_sha,
            manifests, unmatched, referenced_recipes, catalog_recipes, rule_effects,
        )

    manifest_key_counts = collections.Counter(
        (row["format"], row["platform"], row["package"], tuple(row["pg_versions"]))
        for row in manifests
    )
    for key, count in sorted(manifest_key_counts.items()):
        if count > 1:
            unmatched.append(
                {
                    "format": key[0],
                    "package": key[2],
                    "catalog_repo": "mixed",
                    "catalog_extensions": [],
                    "reason": f"duplicate manifest key on {key[1]} PG{','.join(map(str, key[3])) or '-'} appears {count} times",
                }
            )

    source_hashes, source_provenance = _attach_source_hashes(manifests, args.source_root)
    manifests.sort(key=lambda row: (row["format"], row["platform"], row["batch"], row["package"]))
    _write_manifest_outputs(args.output, manifests, source_hashes, source_provenance)

    classifications = _classify_unreferenced_recipes(
        args, referenced_recipes, catalog_recipes, pgdg_covered_recipes
    )
    for filename, payload in (
        ("unmatched.json", unmatched),
        ("aliases.json", alias_records),
        ("quarantine.json", classifications),
        ("source-conflicts.json", source_conflicts),
        ("external-dependencies.json", EXTERNAL_DEPENDENCIES),
    ):
        (args.output / filename).write_text(json.dumps(payload, indent=2, sort_keys=True) + "\n")

    catalog_snapshot = {
        "pgext_head": repo_sha["pgext"],
        "catalog_path": "db/extension.csv",
        "catalog_csv_sha256": catalog_csv_sha256,
        "catalog_db_export_sha256": catalog_db_sha256,
        "catalog_matches_db": catalog_matches_db,
        "catalog_rows": max(0, len(catalog_db_export.splitlines()) - 1),
        "database_snapshot_at": catalog_db_snapshot_at,
        "worktree_dirty": bool(pgext_status),
        "worktree_status_sha256": hashlib.sha256(pgext_status.encode()).hexdigest(),
        "worktree_status": pgext_status.splitlines(),
    }
    (args.output / "catalog-snapshot.json").write_text(json.dumps(catalog_snapshot, indent=2, sort_keys=True) + "\n")

    by_format = collections.Counter(row["format"] for row in manifests)
    abi_by_format = collections.Counter()
    for row in manifests:
        abi_by_format[row["format"]] += len(row["pg_versions"])
    summary = {
        "run_id": args.run_id,
        "production_gate": "closed",
        "repo_sha": repo_sha,
        "pgext_catalog_head": repo_sha["pgext"],
        "pgext_catalog": {k: v for k, v in catalog_snapshot.items() if k != "worktree_status"},
        "generator_sha256": sha256_file(pathlib.Path(__file__)),
        "pgdg_snapshot": repo_stamps,
        "rules": {
            "pg_versions": list(range(PG_MIN, PG_MAX + 1)),
            "dedupe_key": "format+platform+package-template+PG-major-set; expanded artifact coordinates remain unique",
            "canonical_noarch_arch": "aarch64",
            "standard_shard": "sha256(recipe UTF-8) mod 2; B30=0, B31=1",
            "rdkit": "RPM EL9/10 202609.3; DEB D12/U22 legacy PG17-18, D13/U24 PGDG, U26 202609.3 PG15-17",
            "pg_net": "RPM EL8/EL9 & DEB Jammy 0.9.2; EL10 & D12/D13/U24/U26 0.20.5",
            "pg_strom": "EL9/EL10 x86_64 PGDG gaps only: 6.1 on PG15–16, 6.2 on PG17–19",
            "rpm_main_bitcode_recipes": sorted(RPM_MAIN_BITCODE_RECIPES),
            "rpm_main_bitcode_policy": "jobs default to LLVM enabled; rpmspec exact packages plus debug; bitcode in main; extension llvmjit RPM and runtime LLVM dependencies forbidden",
        },
        "jobs": dict(by_format),
        "pg_abi_units": dict(abi_by_format),
        "jobs_by_origin": {f"{f}:{v}": c for (f, v), c in collections.Counter((r["format"], r["origin"]) for r in manifests).items()},
        "jobs_by_class": {f"{f}:{v}": c for (f, v), c in collections.Counter((r["format"], r["build_class"]) for r in manifests).items()},
        "jobs_by_batch": {f"{f}:{v}": c for (f, v), c in collections.Counter((r["format"], r["batch"]) for r in manifests).items()},
        "status": {f"{f}:{v}": c for (f, v), c in collections.Counter((r["format"], r["status"]) for r in manifests).items()},
        "rule_effects": dict(sorted(rule_effects.items())),
        "source_files": len(source_hashes),
        "source_files_missing": sorted(source for source, digest in source_hashes.items() if digest is None),
        "catalog_unmatched_count": len([item for item in unmatched if item["catalog_extensions"]]),
        "pigsty_unmatched_count": len([item for item in unmatched if item.get("catalog_repo") == "PIGSTY"]),
        "pgdg_gap_unmatched_count": len([item for item in unmatched if item.get("catalog_repo") == "PGDG"]),
        "support_unmatched_count": len([item for item in unmatched if not item["catalog_extensions"]]),
        "baseline": {
            "rpm": {"jobs": 1828, "pg_abi_units": 8347},
            "deb": {"jobs": 3114, "pg_abi_units": 14352},
        },
        "baseline_delta": {
            fmt: {
                "jobs": by_format[fmt] - ({"rpm": 1828, "deb": 3114}[fmt]),
                "pg_abi_units": abi_by_format[fmt] - ({"rpm": 8347, "deb": 14352}[fmt]),
                "rule_effects": {k: v for k, v in sorted(rule_effects.items()) if k.startswith(f"{fmt}:")},
                "explanation": "baseline delta is traced by the counters above plus catalog snapshot drift; counters are directional rule effects and are not asserted to sum across overlapping rules",
            }
            for fmt in ("rpm", "deb")
        },
    }
    (args.output / "summary.json").write_text(json.dumps(summary, indent=2, sort_keys=True) + "\n")

    if unmatched or summary["source_files_missing"] or any(not row["source"] for row in manifests):
        return 2
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
