"""Shared options for catalog generation and release-note ingestion."""

import os
from pathlib import Path


def add_site_dir(parser):
    parser.add_argument(
        "-D", "--dir", type=Path,
        default=Path(os.environ.get("PGEXT_SITE_DIR") or "~/pgsty/pgext.cloud"),
        help="Hugo catalog root (PGEXT_SITE_DIR or ~/pgsty/pgext.cloud)",
    )


def catalog_dsn(value):
    """Accept a database name, URI or libpq DSN, as the Go CLI does."""
    if "=" not in value and "://" not in value:
        return "postgres:///" + value
    return value


def add_catalog_dsn(parser, name, **kwargs):
    parser.add_argument(
        name,
        **kwargs,
        type=catalog_dsn,
        default=os.environ.get("PGURL") or "postgres:///pgext",
        help="PostgreSQL name or connection string (default: $PGURL or postgres:///pgext)",
    )
