# pgext

[![Website: pgext.cloud](https://img.shields.io/badge/website-pgext.cloud-336791?logo=postgresql&logoColor=white)](https://pgext.cloud)
[![Release](https://img.shields.io/github/v/release/pgsty/pgext?color=teal)](https://github.com/pgsty/pgext/releases)
[![License: Apache-2.0](https://img.shields.io/badge/license-Apache--2.0-green)](LICENSE)

**PGEXT** is a PostgreSQL extension builder and catalog. Discover extensions,
read their usage guides, find packages for your PostgreSQL version and Linux
system, or build RPM/DEB packages from source.
[Browse the catalog at pgext.cloud](https://pgext.cloud).

This repository contains the catalog data and the Go application behind
PGEXT.CLOUD. The `pgext` CLI collects APT/RPM repository metadata and builds
package availability matrices. It also builds extension RPM/DEB packages
directly from the Pigsty recipes, without PIG or a metadata database.
`pgext serve` exposes the catalog as a web application and JSON query API,
with web assets embedded in the binary and data stored in PostgreSQL.

The static usage guides and package history use `doc.pgext.cloud` as their
canonical hostname. You can also read them on [Cloudflare Pages](https://doc-pgext-cloud.pages.dev/).
The former catalog domain `ext.pgsty.com` has been repurposed. Update bookmarks
and integrations that still use it.

## The catalog today

Catalog snapshot for **2026-12-25**. [PGEXT 1.11.3 release notes and upgrade instructions](releases/v1.11.3.md).

| Layer | Current scope |
| --- | --- |
| Extension directory | **2,975** entries, including packaged, source, and provider-specific extensions |
| Packaged directory entries | **638** marked `packaged`, including PostgreSQL contrib and retained entries |
| Package matrix | **467** distinct package families across **37,360** recorded target slots (34,037 available, 0 missing, 3,323 not applicable) |
| Categories | **16**, covering spatial data, vectors, search, analytics, operations, security, and more |
| PostgreSQL targets | **15, 16, 17, 18, 19** |
| Linux targets | **16** OS/architecture combinations: EL 8/9/10, Debian 12/13, Ubuntu 22.04/24.04/26.04; `x86_64` and `aarch64` |

PGEXT 1.11.3 defaults to PostgreSQL 19 for generated configurations and
`pgext env tool`. The catalog retains EL8 records for PostgreSQL 15–18.
The 14 maintained build targets cover EL9/10, Debian and Ubuntu on both architectures.
Stable PGDG 19 APT and YUM (EL9/EL10) repositories are enabled by default.

The broad directory lives in [`pgext.universe`](db/universe.csv); the packaged
baseline lives in [`pgext.extension`](db/extension.csv). The latter has
638 records. Of these, 73 are PostgreSQL contrib modules. The remaining
extensions belong to 467 independent package families. The homepage
uses Universe's `packaged` flag, while its package and slot totals come from
the active `pgext.pkg` matrix. A package can provide several extensions;
matrix slots include missing and unsupported combinations, not just successful
builds. Availability varies by PostgreSQL major version, OS, architecture,
and repository; consult the [package matrix](https://pgext.cloud/matrix) for
a specific target or [`/api/v1/meta`](https://pgext.cloud/api/v1/meta) for the
running service's current totals.

## Explore the catalog

Use the [catalog](https://pgext.cloud) to:

- **Find extensions** by category, license, language, or PostgreSQL version.
- **Plan installation** with dependency, preload, and compatibility information.
- **Choose packages** from PGDG and Pigsty, with versions, checksums, and download links.
- **Read usage guides** in English and Chinese, with links to upstream sources.

The JSON query API is available without running a local instance:

```bash
curl 'https://pgext.cloud/api/v1/ext?q=vector'
curl 'https://pgext.cloud/api/v1/ext/vector/files?pg=18&os=el9.x86_64'
curl 'https://pgext.cloud/api/v1/matrix?repo=pgdg'
```

See the [server reference](server/README.md) for endpoints,
filters, and server options.

## Install

Download a binary for Linux or macOS (`amd64`/`arm64`), or a Linux `deb`/`rpm`
package, from the [releases](https://github.com/pgsty/pgext/releases), and put
`pgext` on your `PATH`. Homebrew users can run `brew install pgsty/infra/pgext`.
To build from source, use Go 1.27.5.

```bash
git clone --branch v1.11.3 --depth 1 https://github.com/pgsty/pgext.git
cd pgext
make build
./pgext --version
```

For a source build, use `./pgext` in the examples below.

## Build extensions

Build PG15–19 extensions on EL 9/10, Debian 12/13, or Ubuntu 22.04/24.04/26.04
on `amd64` or `arm64`. Prepare the environment once inside the Linux host or
container. System package operations require root or sudo.

```bash
pgext env
pgext env repo
pgext env tool --pg 19
pgext env spec

# For Rust/pgrx extensions; select the recipe's cargo-pgrx version:
pgext env rust
pgext env pgrx --pg 19            # defaults to cargo-pgrx 0.20.1
```

Then run the complete pipeline or its individual stages:

```bash
pgext pkg pgvector --pg 19

pgext get pgvector --pg 19
pgext dep pgvector --pg 19
pgext mak pgvector --pg 19
```

`make` is the command name; `m`, `mk`, and `mak` are aliases. Examples use
`mak`. It builds and verifies packages from prepared inputs; `pkg` runs
`get → dep → mak` and stops on failure. Both preserve debug packages by default.
Use `--pg 18,19` for multiple majors. For regular extension builds, omitting
it selects installed majors supported by the recipe within PG15–19.
Extension names such as `vector` resolve to their source package (`pgvector`).
For IvorySQL, `pgext pkg ivorysql-contrib` defaults to PG19. Use
`--pg 18` for IvorySQL 5.7 or `--pg 18,19` to build both bundles.

Build commands choose metadata from `--catalog`, then
`$XDG_CONFIG_HOME/pgext/extension.csv` (normally `~/.config/pgext/extension.csv`),
then the embedded `db/extension.csv`. They run without PIG or `PGURL`.
Recipes default to `~/rpmbuild` or `~/debbuild`; use `--spec-dir` to select a
checkout, or `pgext env spec --from /path/to/recipes` to install one.
Use the published recipe archives for this CLI. Development trees that split
Percona, Babelfish or OrioleDB into a core, SDK and separate components
require the native bundle targets in those trees.

Preview a build without downloading, installing, or compiling. This also
works on macOS with a local recipe checkout:

```bash
pgext pkg vector --pg 19 --plan --platform u24.arm64 \
  --spec-dir ../deb/debbuild --json
```

The workspace defaults to `~/ext` (`--work-dir` overrides it): source archives
go to `src/`, isolated build trees to `tmp/`, verified packages to `pkg/`, and
stage logs plus `result.json` manifests to `log/run-*/`. Use `--json` for a
machine-readable result, `--mirror` on source/environment commands that support
it to prefer the China mirror, and `--checksums` for a filename-to-SHA256 source
manifest. Building produces local artifacts; installation and publication are
separate operations.

See [the build workflow](https://github.com/pgsty/pgext/blob/v1.9.1/docs/build-workflow.md) for Docker integration,
local recipes, source verification, outputs, and migration from PIG.

## Manage repositories

`pgext repo` manages Linux package sources using the same repository definitions
as `confgen` and Pigsty. It supports repository names, modules, regional mirrors,
configuration previews, backups, and guarded restores without a database.

```bash
pgext repo list
pgext repo show pgsql --platform u24.arm64 --mirror
pgext repo add pgdg pigsty --dry-run
sudo pgext repo add pgdg pigsty --update
sudo pgext repo set all --replace --mirror
pgext repo status
sudo pgext repo rm docker
sudo pgext repo restore <backup-id>
```

`all` selects `node,pgsql,infra`. `add`, `set`, and `rm` normally manage only
PGEXT-owned files. `set --replace` backs up and migrates conflicting PGDG and
Pigsty definitions within the selection. For APT, migration preserves enabled
`deb-src` indexes and uses the same signing key for both indexes. If the
component lists differ, migration stops before changing files.
`set` updates the cache by default. Use `--dry-run` to inspect changes
and `--json` for scripts. The old database-backed repository
summary is available as `pgext repo summary`.

The current EL deployment baselines are 9.9 and 10.3. To preview a PGDG source
for another host, specify its actual minor release, for example
`pgext repo show pgdg19-nonfree --platform el10.x86_64 --os-version 10.3`.

## Run it locally

With PostgreSQL running, create a database and initialize the catalog using
a role that can create the `pgext` schema. Initialization loads the catalog
shipped with the binary, downloads repository indexes, and builds the package
matrix. The English and Chinese usage guides ship in the source checkout.
Run the following commands from the root of the matching checkout (for this
release, `v1.11.3`), or point `PGEXT_SOURCE_DIR` at that directory.

```bash
createdb pgext
export PGURL='postgres:///pgext'

pgext init
pgext doc load --dry-run
pgext doc load
pgext serve
```

Open [http://localhost:8432](http://localhost:8432). With the server running,
`curl -f 'http://localhost:8432/api/v1/ext/pg_ngt/doc?lang=en'` returns the
English usage guide. A regular database owner can initialize the catalog.
Only a superuser installation creates the optional legacy B-tree operator
class `pgext.version_ops`. The CLI and web application use the same package
ordering functions with either role.

For slow links or unattended jobs, `pgext init`, `fetch`, and `reload` accept
`--fetch-timeout 5m`. The limit applies to each HTTP request through the end
of the download. The default of zero keeps the request duration unlimited.

Starting with v1.11.3, the default catalog is the local `pgext` database,
equivalent to `psql pgext`. If your catalog uses the previous default, set
`PGURL=postgres:///data` in your shell, scripts and service environment. The global
`-d, --database` flag overrides `PGURL`. The subcommand options
`serve --db`, `doc load --pgurl` and `doc dump --pgurl` take precedence over
both. To listen on port 8080 with an explicit connection string, run

```bash
pgext serve --db 'postgresql://postgres@%2Ftmp:5432/pgext' --listen :8080
```

## Upgrade from v1.11.x

Back up the catalog and run `pgext schema` before starting the new server.
It resolves 17 known package naming conflicts and enforces a single lead
extension per package. API clients using bootstrap format `b37` should group
entries by `pkg` and use `lead_ext` to identify the lead.

Existing IDs are unchanged from v1.11.2. The new `kyber` entry has ID
`2845`. If you are upgrading from v1.11.0 or v1.11.1,
update references to `pg_pinecone` from `102285` to `1995`. Follow the
[v1.11.3 refresh steps](releases/v1.11.3.md#refresh-a-standalone-catalog)
to update the catalogs, guides and package matrix.

## Upgrade package ordering from v1.10.0

For a full catalog refresh on v1.9.2 or v1.10.0, apply the
[three-ID migration](releases/v1.11.0.md#upgrade-the-standalone-catalog)
before loading Universe. Use the v1.11.3 binary and matching source checkout.

To keep your existing catalog and upgrade package grouping and ordering, back up
the database and verify `PGURL`. Run the **v1.11.3** binary as the schema
owner before starting the new web service.

```bash
: "${PGURL:?Set PGURL to the standalone database}"
psql "$PGURL" -X -c 'SELECT current_database(), current_user' &&
  pgext schema -d "$PGURL" &&
  pgext parse -d "$PGURL"
```

`pgext schema` updates the legacy package groups, installs the native RPM and
Debian version functions and refreshes the two repository views in place.
Omit `--force` to preserve data.
`pgext parse` rebuilds the binary and availability tables with RPM epochs
from the repository cache. If the cache is missing or incomplete, use
`pgext reload` to fetch it first. A standalone `recap` cannot recover lost
epochs. By default, parsing stops if a previously populated active repository
loses its cached index or returns no entries. Use `--best-effort` only when
you intend to publish a partial catalog.

## Commands

```text
pgext init                    # load the bundled catalog and fetch package data
pgext serve                   # serve the web UI and JSON API
pgext status                  # show catalog and repository status
pgext repo list               # list available Linux package repositories
pgext repo summary            # show fetched repository metadata in the database

pgext reload                  # fetch repository metadata and rebuild the matrix
pgext rescan                  # scan local Pigsty repositories and rebuild it
pgext fetch                   # fetch APT/RPM repository metadata
pgext scan                    # scan local repository metadata
pgext parse                   # parse cached metadata and rebuild the matrix
pgext recap                   # rebuild package availability from parsed data

pgext info <name>             # show packaged extension metadata (alias: ext)
pgext matrix <name>           # show a package availability matrix
pgext bin <name> -p 18 -o el9  # show binary packages and download URLs

pgext env                    # inspect the build environment (no database)
pgext env repo               # alias for `pgext repo set` (prepare builder repositories)
pgext env tool               # install build tools and PG19 development files by default
pgext env spec               # install or update RPM/DEB recipes
pgext get <name>             # download source inputs
pgext dep <name> --pg 19     # install recipe dependencies
pgext mak <name> --pg 19     # build and verify packages from prepared inputs
pgext pkg <name> --pg 19     # get → dep → mak

pgext gen site                # refresh the standalone Hugo catalog
pgext gen conf                # refresh Pigsty roles/node_id/vars for all active platforms
pgext gen all                 # refresh all sites and Pigsty configuration
pgext gen lint [--pair]       # lint bilingual usage stubs (and EN/ZH pair parity)
pgext doc load [--dry-run]    # sync stub/ and stub-zh/ into pgext.doc
pgext doc dump                # export pgext.doc into stub/ and stub-zh/
pgext sync github             # refresh the GitHub cache, add --backfill to update Universe
pgext pgxn                    # export PGXN metadata to standalone reports
```

Run `pgext help <command>` for command-specific options. `pgext reload` reads
the current repository manifests, validates and parses their metadata, and
publishes the parsed package tables and availability matrix atomically.
Use `pgext matrix` for package availability and `pgext pkg` for the build
pipeline. See the [1.8 upgrade notes](https://github.com/pgsty/pgext/blob/v1.8.0/docs/releases/v1.8.0.md) for repository
migration, the API field changes, and optional cleanup of the legacy SQL view.

`pgext info` queries the 638 packaged entries. The web catalog and
`GET /api/v1/ext/{name}` cover all 2,975 entries, including `pg_ngt`.

## Development

```bash
go test ./...                 # Go unit tests
node --test server/*_test.mjs  # frontend behavior tests
make check-stubs              # validate usage Markdown
make build                    # build the pgext binary
```

### Check Pigsty and PIG package aliases

Extension categories such as `pgsql-stat` use the default major's package list.
For a PG18 cluster, set `pg_version: 18` and replace `pgsql-stat` with
`pg18-stat` wherever it appears in `pg_extensions` or `repo_extra_packages`.
Changing `pg_version` alone updates package names but keeps the same extensions.

`pgext gen conf` and the final step of `pgext gen all` write to `~/pigsty/roles/node_id/vars` by default. Use the current source and a temporary directory to preview changes. With the local `pgext` catalog (or `PGURL` set) and sibling Pigsty and PIG checkouts, run the following from the PGEXT checkout.

```bash
go run . status
out=$(mktemp -d)
go run . gen conf --output "$out"
for f in "$out"/*.yml; do diff -u "../pigsty/roles/node_id/vars/${f##*/}" "$f"; done
(cd ../pig && PIG_TEST_PIGSTY_VARS="$out" go test -count=1 ./cli/ext ./cli/repo -run '^TestPigsty')
```

The generator warns if the repository cache and package matrix are out of sync. It reads the last published matrix. Before refreshing that matrix, check that the target repositories serve the new packages. Generate Pigsty's maps and PIG's embedded catalog from the same snapshot.

### Generate the static site

The Go generator in this repository writes bilingual extension pages, catalog CSVs, Galaxy data and the package matrix to the [Hugo checkout](https://github.com/pgsty/pgext.cloud). That repository owns the layouts and editorial content and builds [doc.pgext.cloud](https://doc.pgext.cloud/).

The destination defaults to `~/pgsty/pgext.cloud`. Set `PGEXT_SITE_DIR` to change it or pass `-D, --dir` to override the environment. When generating into an empty directory, the CLI copies the Hugo inputs from the sibling site checkout. Use `--site-source` to select another source checkout.

```bash
make gen                                 # run the generator from this CLI checkout
pgext gen site -D ../pgext-preview        # pages, matrix downloads and catalog CSVs
pgext gen page vector                    # English and Chinese detail pages for vector
PGEXT_SITE_DIR=/tmp/preview pgext gen matrix
```

The `page`, `list`, `os`, and `matrix` commands also accept `-o, --output` for the content directory. Matrix downloads go into the adjacent `static/matrix/`, or under an explicit `--static-output`. The `cc`, `io` and `conf` generators have their own destinations.

Use `pgext gen site` for the current catalog. The legacy Python generators
`bin/gen-ext.py`, `bin/ext-index.py`, `bin/list-cate.py`, `bin/list-lang.py`
and `bin/list-license.py` target older page layouts and are deprecated.

Generation reads the local `pgext` database by default. Override it with `-d, --database` or `PGURL`. Usage guides come from the pgext source checkout. From another directory the CLI uses `~/pgsty/pgext`. Set `PGEXT_SOURCE_DIR` to select a different checkout. Page generators also accept `--stub-dir`. Use `make build` or `make dev` in the site checkout to render or preview the resulting tree.

Edit the English and Chinese RPM/DEB release notes in `~/pgsty/pgext.cloud/content/release/`. Run `python3 bin/changelog.py` to regenerate `db/changelog.csv` from those notes. The script accepts the same `-D, --dir` and `PGEXT_SITE_DIR` site-root overrides.

PR and push checks run the changelog generator's unit tests. The weekly and manually dispatched drift check compares `db/changelog.csv` against the bilingual release notes on the site repository's default branch.

For v1.9.0 installations, migrate the four PolarDB Universe IDs before replacing
the catalog. See the [v1.9.1 release notes and upgrade procedure](https://github.com/pgsty/pgext/blob/v1.9.1/docs/releases/v1.9.1.md).

For existing standalone catalogs with v1.8.0 data, see the [catalog ID upgrade](https://github.com/pgsty/pgext/blob/v1.9.0/docs/releases/catalog-id-upgrade.md) before synchronizing new snapshots.

Catalog snapshots and schema definitions live in `db/`. English and Chinese
usage sources live in `stub/` and `stub-zh/`, and are loaded separately into
`pgext.doc` with `pgext doc load` (or its wrapper `bin/load-stub`). Follow the
[stub documentation SOP](https://github.com/pgsty/pgext/blob/v1.9.1/docs/stub-documentation-sop.md) for source review,
validation, and loading.

## Related projects

- [PGSTY](https://pgsty.com) — open-source PostgreSQL software, infrastructure, and services.
- [Pigsty](https://pigsty.io) — a PostgreSQL distribution with monitoring, high availability, and backups.
- [PIG](https://pig.pgsty.com) — install PostgreSQL and extensions through APT/DNF.
- [PG.CENTER](https://pg.center) — PostgreSQL manuals, reference material, and a knowledge graph.

## License

[Apache License 2.0](LICENSE) © [Ruohang Feng](https://vonng.com)
