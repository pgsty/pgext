# Repository Guidelines

## Static catalog

The sibling `~/pgsty/pgext.cloud` checkout owns the Hugo site at `doc.pgext.cloud`. From this CLI checkout, `make gen` runs the current source generator. `pgext gen site` selects the destination with `-D, --dir`, then `PGEXT_SITE_DIR`, then the default checkout. Build with the site's Makefile and follow its `AGENTS.md` and `go.mod` for Hugo and OINK requirements and warning review.

Daily discovery and Universe/doc propagation run from `~/pgsty/pgext` using its catalog and bilingual stubs. Their PGEXT application checks target the Go service at `pgext.cloud`. Static-site generation is a separate maintenance task.

## Review Execution

The user revoked automatic Claude / Claude Code / Opus review on 2026-10-01 because the account is unavailable. Do not invoke, retry, or probe Claude based on earlier conversations, run ledgers, or legacy instructions; resume only if the user explicitly requests it again. The current agent performs source verification, metadata and documentation review, tests, and acceptance checks. Claude review is not a completion requirement, and its absence must not block routine discovery, intake, or propagation or produce repeated account-error notifications. All existing quality checks below remain required.

## Project Structure & Module Organization

`cmd/` exposes the Cobra command surface, while `cli/` carries the data-fetch, parse, and recap pipelines. `server/web/` supplies the embedded web application. `db/`, `stub/` and `stub-zh/` supply catalog data and usage sources. The site checkout owns Hugo content, layouts and bilingual RPM/DEB release notes. Treat `public/` and any other build artefacts as disposable—rebuild instead of editing them.

## Build, Test, and Development Commands

- `make dev`: preview the embedded Go web app locally. Use `make dev` in the site checkout for the Hugo preview.
- `make build`: compile the pgext CLI. The site checkout has its own `make build` target.
- `go run .`: execute the CLI entrypoint (`pgext`) for tasks like `pgext reload`.
- `go run . serve`: run the self-contained PGEXT.CLOUD web app + JSON query API at http://localhost:8432 (assets embedded from `server/web/`, data queried live from the `pgext` schema via `--db`/`$PGURL`; see `server/README.md`).
- `go test ./...`: run Go unit tests across `cli/` (add `-cover` when needed).
- `make dump` / `make load`: sync PostgreSQL metadata using `PGURL`; confirm the target database first.

## Coding Style & Naming Conventions

Format Go code with `gofmt` (Go 1.27.5) and keep imports sorted via `goimports`. Use descriptive exported names for shared structs (e.g., `BinaryPackage`) and lower-case verb/noun pairs for Cobra commands (`reload`, `status`). Stick with `logrus` for logging to stay compatible with the root setup. Hugo Markdown files remain lower-case with front matter matching existing sections, and Python helpers should follow snake_case and PEP 8.

## Testing Guidelines

Author table-driven Go tests like `cli/generator_test.go`, placing `_test.go` files next to the code they cover. Run `go test ./...` before opening a PR, and lean on `go test ./cli -run CleanVersion -v` while iterating. Mock external services or isolate pure functions to keep tests deterministic, and add lightweight schema checks for generated CSV or JSON when touching the build scripts.

## Commit & Pull Request Guidelines

Use short, imperative commit subjects (`add hugo hextra theme`) and avoid bundling unrelated site, CLI, and data updates. Pull requests should explain motivation, highlight the main changes, and list the validation commands you ran (`make build`, `go test ./...`). Include links or screenshots whenever Hugo UI output changes.

## Data & Environment Notes

Export `PGURL` before running database-dependent commands, ideally using a scoped role. For current local `pgext` metadata and Universe curation work, use the `data` database on the local PostgreSQL socket, for example `PGUSER=postgres psql -h /tmp -p 5432 -d data`; the schema is `pgext`. Do not assume a bare `postgres:///` connection is correct, because it can land in the `postgres` database where the `pgext` schema may not exist. Review tracked CSV diffs in `db/` for unexpected churn, and activate the project virtualenv (`source ~/.venv/bin/activate`) when invoking Python generators.

### Catalog Version Format — Mandatory

The user established this non-negotiable rule on 2026-11-05:

- In the authoritative source catalogs `data.pgext.extension` and `data.pgext.universe`, `version`, `rpm_ver`, and `deb_ver` must not contain snapshot or packaging suffixes. In particular, never put `+git...`, `~...`, or `-git...` into these fields. Apply the same rule to their tracked CSV exports.
- Numeric versions may have any number of dot-separated components: `0`, `1.0`, `1.2.3`, `8.4.8.10`, and numeric calendar versions such as `20260212` are all acceptable. The user's examples do not impose a two- or three-component limit. Do not truncate, pad, reformat, or null out a real numeric version merely because of its component count.
- `rpm_ver` and `deb_ver` follow actual available package versions after removing packaging prefixes/suffixes. `version` normally follows the latest upstream release or the higher package version; an existing shorter extension/control version may remain. Do not lower a valid release version merely to match a shorter control version, or mechanically copy a distribution-wide package version into every companion extension.
- For the 2026-11-05 audit, leave every Omni/Omnigres version unchanged. The existing 2026 baseline, including package version `20260212`, is accepted by the user.
- Never store `+git`, commit hashes, snapshot suffixes, `-rc`, `~rc`, alpha/beta/dev labels, epoch prefixes, or package release/revision suffixes in these three fields. This prohibition also applies after a snapshot package is actually published. A raw upstream/control/package version does not create an exception.
- Preserve exact source versions and provenance in source evidence, source URLs, tarball filenames, and raw package metadata such as `pgext.bin.ver`; use `comment` only for a necessary brief caveat. Keep real SQL version strings unchanged in executable examples. These raw values must not be copied back into the normalized catalog version fields.
- Do not fabricate a release or discard known version information to satisfy a formatting check. Treat a genuine SQL/control revision separately from a Git snapshot or distribution suffix, and preserve its exact spelling in source evidence and executable SQL.
- Before any catalog write/export, check changed version fields for forbidden suffixes. Keep suffix removal separate from decisions about which upstream release or published package version the catalog should represent.

Catalog `comment` values must be as short as possible: use a few words when sufficient. Do not put audit narratives, evidence dumps, build histories, or explanations already apparent from the version fields into `comment`; keep those in the audit report or documentation.

In both source catalogs, `license` is one short primary license name. Use the packaged catalog spelling for the same license, including standard identifiers such as `BSD-2-Clause` and meaningful `-only` and `-or-later` suffixes. For an explicit MIT/Apache-2.0 choice, use `MIT` as the catalog label. For bundled components, label the extension's own code and preserve component notices in the package. Use concise names for vendor terms, such as `Matroid-SAL-1.0` and `Tecnisys-Community-1.0`. Keep the original upstream grant in `universe.license_url`.

`pgext.universe.pg_ver` records each extension's independently documented PostgreSQL compatibility, including historical majors such as `9.6` and gaps between supported versions. Preserve those values when updating package metadata and add majors supported by new evidence. The PG15–19 packaging window applies to `pgext.extension.pg_ver` and to `rpm_pg` / `deb_pg` in both catalogs.

### Package Sources and Gap Builds

- On 2026-11-09 the user explicitly selected PIGSTY as the principal supplier for `login_hook`, including its RPM side. Keep `extension.repo`, `rpm_repo`, and `deb_repo` at PIGSTY, with matching Universe supplier fields.
- `pg_search` source metadata contains only its upstream source tarball. The user explicitly forbids custom dependency-license collection scripts in its RPM/DEB recipes and source metadata.
- `repo`, `rpm_repo`, and `deb_repo` describe the principal package supplier. Keep PGDG as the source when it supplies most supported coordinates; Pigsty may fill missing OS/architecture/PostgreSQL combinations without taking over that classification. Preserve the existing curated overall `repo` label, including PGDG-dominant entries with a Pigsty DEB side; use `MIXED` where the catalog already distinguishes principal RPM and DEB suppliers. Do not replace this curation with a formula based on recipe ownership or a single batch.
- When any of these fields is `MIXED`, prefer `PIGSTY` for a format if the Pigsty repository provides its own packages across every supported PostgreSQL, OS and architecture combination. Check the published version and extension payload for each combination. When both formats qualify, set all three supplier fields to `PIGSTY`.
- Before newly reclassifying a supplier as PGDG, verify current PGDG packages cover every supported OS × architecture × PostgreSQL coordinate on the relevant RPM or DEB side. Changing overall `repo` to PGDG requires coverage on both supported sides. A complete side may justify changing only `rpm_repo` or `deb_repo`; partial coverage must not be presented as complete coverage.
- Coverage and equal normalized version strings alone do not justify changing an existing principal supplier. Check the raw RPM epoch/version/release or DEB version with the native package comparator, prerelease status, installed package contents, functional differences, and the existing curated supplier. Removing suffixes is a catalog display rule, not a package-comparison rule: `1.7.0~rc0` is not equivalent to `1.7.0`, and `14.3.0-1PGDG` is not the same build as `14.3.0-9PGSTY`. Vendor suffix ordering alone is not evidence of a newer upstream release or a reason to reclassify a supplier.
- The user reconfirmed on 2026-11-05 that AGE and the Citus family retain Pigsty as their principal supplier. Keep AGE's Pigsty RPM baseline at `1.8.0` and Citus/Citus Columnar's Pigsty package baseline at `14.3.0`; verify each package side independently rather than promoting an unpublished DEB recipe or changing suppliers from normalized version equality.
- A local SPEC, DEB recipe, successful build, or newer candidate version proves build capability, not a change of supplier. `extra.rpm` / `extra.deb` and Universe `rpm_build` / `deb_build` record that capability independently. `rpm_pg` / `deb_pg` cover the supported package range across suppliers, not just the majors built in the current run.
- Before importing a batch, use current PGDG metadata and the gap policy in `bin/rebuild_manifest.py` to select publication coordinates. Preserve full build outputs separately. For PGDG sides, publish Pigsty packages for missing coordinates; a version lead alone does not authorize publishing replacements. Record functional exceptions such as TimescaleDB TSL and narrowly scoped security fixes explicitly; end a security exception once PGDG supplies the fixed release. Verify companion extensions in multi-extension packages rather than assuming that a primary package supplies every family member.

## Local `pgext` Schema Table Guide

The local working database is `data`, schema `pgext`. The main curated extension universe is `pgext.universe`; the packaged baseline catalog remains `pgext.extension`. `pgext.extension_all` is an obsolete name and must not be used as an intake target.

Core catalog and package pipeline:
- `pgext.extension`: baseline curated catalog for packaged Pigsty/PGDG extensions.
- `pgext.universe`: canonical ecosystem-wide catalog for packaged, source-only, provider-only, and discovered PostgreSQL extensions, with one row per canonical extension name.
- `pgext.doc`: one row per `pgext.universe` extension, containing English Markdown from `stub/` and Chinese Markdown from `stub-zh/`; `bin/load-stub` synchronizes the complete bilingual corpus atomically.
- `pgext.category`, `pgext.pg`, `pgext.os`, `pgext.status`: category, PostgreSQL version, OS target, and lifecycle status dimension tables.
- `pgext.repository`, `pgext.repo_data`, `pgext.apt`, `pgext.dnf`, `pgext.bin`, `pgext.pkg`: repository configuration, raw repository metadata cache, parsed APT/RPM package metadata, normalized binary package rows, and final package availability matrix.
- `pgext.changelog`: per-package release history distilled from `~/pgsty/pgext.cloud/content/release/{rpm,deb}{,.zh}.md` by `bin/changelog.py` into `db/changelog.csv` (aligned batch dates, normalized pkg names, merged RPM/DEB sides, bilingual notes).
- `pgext.counter`: per-extension visit/download counters; `pgext serve` accumulates increments in memory and flushes them additively every minute.

Reporting views:
- `pgext.active_pg`, `pgext.active_os`: active PostgreSQL and OS targets.
- `pgext.pkg_pgdg`, `pgext.pkg_pigsty`: what-if variants of `pgext.pkg` as if only that repository organization existed (AVAIL recomputed from `pgext.bin` per org, real-world N/A preserved, everything else MISS); `pgext serve` inlines the same logic for `/api/v1/matrix?repo=pgdg|pigsty` and the `/repo/PGDG`, `/repo/PIGSTY` matrix pages.
- `pgext.pig`: website/reporting view joining extension metadata with package availability.
- `pgext.summary`: high-level totals for website/reporting output.

## End-to-End New Extension Intake SOP

Use this workflow whenever the user asks to “新收录一个扩展”, add or index a new extension, put a project into `pgext.universe`, or when an explicitly authorized discovery run finds an unlisted extension. This is an end-to-end workflow: every accepted new extension must finish Universe curation, bilingual stub creation, and `pgext.doc` synchronization. It is broader than a stub-only request and explicitly authorizes both `stub/` and `stub-zh/` for the accepted extension.

### Completion Contract

An extension is `DONE` only when all of these are true:

1. Authoritative upstream evidence proves that the candidate is a real PostgreSQL extension and identifies its canonical extension name.
2. A reviewed row exists in local `data.pgext.universe`, and `db/universe.csv` contains the exact exported row with no unrelated generated-data churn.
3. `stub/<extension>.md` and `stub-zh/<extension>.md` both exist, satisfy the repository document contract, and have been checked against version-specific official sources.
4. `bin/load-stub --dry-run` succeeds, the complete bilingual corpus is loaded atomically into local `data.pgext.doc`, and the target row plus global cardinality/metadata/content checks pass.

Universe intake, CSV export, stub source validation, `pgext.doc` loading, generated-site builds, package builds, commits, pushes, and publication are distinct layers. Do not claim or perform the later build/repository/publication layers unless the user separately requests them.

### Phase 0: Establish Scope, Database, and Baseline

- Start with the current branch, `git status --short --branch`, and the exact in-scope candidate list. Preserve all existing user changes and do not rewrite unrelated Universe rows or stubs.
- Connect explicitly with `PGUSER=postgres psql -X -h /tmp -p 5432 -d data`; confirm `current_database() = 'data'`, `to_regclass('pgext.universe')`, and `to_regclass('pgext.doc')` before mutation.
- Inspect the current schema rather than relying on an older prompt or migration. Use `db/schema.sql`, `information_schema.columns`, table comments, constraints, and several comparable rows as the field contract.
- Search for existing rows by case-insensitive `name`, `pkg`, repository URL, homepage, control URL, and PGXN URL. Resolve aliases, renamed projects, forks, and multi-extension distributions before treating a discovery as new.
- Before modifying the database, export `pgext.universe ORDER BY id` to a temporary file and compare it with tracked `db/universe.csv`. Record or resolve pre-existing drift instead of attributing it to the new row.

### Phase 1: Prove Admission and Canonical Identity

- Require extension evidence from the exact release or source revision: a control file or PGXN `META.json`, versioned extension SQL, and documented `CREATE EXTENSION` support. A PostgreSQL-related client, driver, proxy, migration tool, benchmark, operator, or standalone utility is not enough.
- Inspect authoritative material in this order: control and versioned SQL files; the extension-specific subdirectory in a monorepo; official README/documentation; tagged release notes or changelog; PGXN metadata; official vendor documentation for provider-only extensions; source/API metadata for activity and repository facts.
- For a multi-extension distribution, create one Universe row per actual extension name. Put the distribution/project handle in `pkg`, choose the primary extension as `lead_ext`, and keep the family together during review.
- Headless, `need_ddl=false`, or provider-only entries still require an authoritative extension identity and enablement boundary. Do not fabricate an open-source repository, SQL surface, control setting, compatibility claim, or `CREATE EXTENSION` example.
- If the authoritative sources conflict on name, version, license, compatibility, or operational requirements, stop the affected item as `NEEDS_REVIEW`, `BLOCKED_NAME`, or `BLOCKED_SOURCE`; do not guess a row merely to complete the batch.

### Phase 2: Curate the `pgext.universe` Row

Use an explicit column list and fill every field from evidence or a deliberate catalog decision:

- Identity: allocate the next stable `id` under a table lock; store the control/`CREATE EXTENSION` name in `name`, the source distribution in `pkg`, the family primary in `lead_ext`, and one valid `pgext.category` value in `category`.
- Status: set `packaged=true` only when the extension belongs to the approved packaged baseline represented by `pgext.extension`; an upstream tarball or binary release alone does not make it packaged here. Set `lifecycle` and `kind` (`standard`, `preload`, `puresql`, or `headless`) from current upstream behavior.
- For components supplied only through the `polardb-17` kernel package, keep their verified RPM/DEB mappings and bilingual guides in Universe with `packaged=false`.
- Classification: verify `kernel`, `vendor`, `contrib`, primary implementation `lang`, the primary `license` as described above, and concise stable `tags`. Use `NULL` for unknown facts rather than an attractive guess.
- Version and sources: apply the catalog version policy above: normally use the latest verified upstream release for `version`, while preserving an intentional shorter extension/control version; retain exact nonconforming upstream strings in source evidence. Populate stable public `url`, `repo_url`, `home_url`, `doc_url`, `license_url`, `control_url`, `author_url`, `cargo_url`, and `pgxn_url` as applicable. Prefer tag-specific file URLs for version-specific evidence and check that every stored URL resolves.
- Runtime: derive `has_bin`, `has_lib`, `need_ddl`, `need_load`, `trusted`, `relocatable`, `libs`, `schemas`, and `pg_ver` from the control file, build metadata, source, and official documentation. Do not infer preload, restart, privileges, or PostgreSQL-major support from project category or language.
- Relationships: populate `requires` and `see_also` only with canonical Universe names. Treat `required_by` as a derived reverse-dependency cache; run `SELECT pgext.refresh_deps()` when forward dependencies change, then inspect every resulting `required_by` delta.
- Packaging: leave `tarball`, `pgrx_ver`, RPM, and DEB fields null/false for a source-only intake unless current package/build evidence justifies them. Do not turn intake into a package-availability claim.
- Activity: collect `stars`, subscriber/watch count, forks, `repo_created_at`, `last_commit`, `last_release`, `last_active`, and `checked_at` from current upstream APIs and release metadata. Normalize activity dates to UTC calendar dates.
- Description: write concise factual `en_desc` and natural `zh_desc`; keep `comment` to a few words where possible and reserve it for essential conflicts or operational boundaries. No audit narratives or build histories in `comment`. Keep `extra` small and stable; never store evidence dumps or workflow notes there. Set `mtime` to the catalog-change date.

Perform the insert in a transaction with `LOCK TABLE pgext.universe IN SHARE ROW EXCLUSIVE MODE`, keep the self/family `lead_ext` foreign key valid, and re-check uniqueness, category/family references, dependency names, required non-null fields, and row count before commit. After commit, query the full row vertically and compare it field-by-field with the evidence notes.

Export through the confirmed local socket using the Make-safe percent-encoded URI:

```bash
make PGURL='postgresql://postgres@%2Ftmp:5432/data' dump
```

`make dump` rewrites several tracked CSVs. Confirm that the intended result is exactly the new/updated Universe row and that other CSVs did not drift. Never discard unrelated user changes to make the diff look clean.

### Phase 3: Create the English and Chinese Stubs

- Create `stub/<name>.md` and `stub-zh/<name>.md` for every newly accepted canonical name. Read any existing files before deciding whether this is a create, material refresh, or no-op.
- Follow the full Extension Stub Documentation Workflow below. The English file must use exactly one `## Usage`; the Chinese file must use exactly one `## 用法`. `Sources:` or `来源：` plus official linked bullets must be the first content after the H2.
- Use the same version-specific official URL multiset in both languages. Keep fenced code blocks and inline identifiers synchronized; translate the explanation into natural technical Chinese without translating SQL identifiers, GUCs, package names, extension names, operators, paths, or configuration values.
- Cover the smallest real core workflow, important user-facing objects, configuration and privileges, dependencies, preload/restart behavior, PostgreSQL compatibility, maintenance implications, and failure/security boundaries. Omit unsupported claims, generic build instructions, badges, marketing benchmarks, and unrelated project history.
- For `need_ddl=false` or provider-only entries, document the actual enablement path and do not add `CREATE EXTENSION` merely for consistency with other stubs.

### Phase 4: Validate and Load `pgext.doc`

- Run the compatible Phase B pair lint when a bound run directory/manifest exists. For a focused check, run `go run . gen lint --pair <name>`. The pair must have matching source URLs, code fences, inline identifiers, and heading levels, with no front matter, H1, placeholder, unclosed fence, or language inversion.
- Check every official source URL, inspect the final stub diffs, run `git diff --check`, and run the loader tests:

```bash
go test ./cli
```

- Query `pgext.universe` and `pgext.doc` counts before loading. The loader synchronizes the entire Universe corpus, not only the new row: extra stub files merely warn and are excluded, but a missing or empty English/Chinese file for any Universe entry blocks the transaction.
- Always run the complete transactional dry-run first, against the explicit local database:

```bash
bin/load-stub --dry-run --pgurl 'host=/tmp port=5432 dbname=data user=postgres'
```

- Only after dry-run and source/diff checks pass, perform the authorized local load:

```bash
bin/load-stub --pgurl 'host=/tmp port=5432 dbname=data user=postgres'
```

- Postflight must prove: `pgext.doc` count equals `pgext.universe`; no `en_doc` or `zh_doc` is null/blank; the target `id`, `ext`, `pkg`, and URL metadata match Universe; there are no catalog foreign-key remnants; and the stored English/Chinese bodies exactly equal the two files, preferably by both direct comparison and content hash.
- Report source validation, Universe/CSV diff, stub lint, dry-run, committed `pgext.doc` load, tests, and any blocked candidates separately. Do not call a row `DONE` if only research, drafting, or dry-run completed.

### Daily Discovery Mode

Use this mode only for an explicitly authorized recurring discovery task. Each run must browse live sources and use local Universe state for deduplication.

- Check PGXN recent releases/distributions, PostgreSQL.org news and community announcements, the latest Postgres Weekly issue/archive, GitHub repository/code/release search, and general web search. Rotate focused queries such as `"PostgreSQL extension"`, `"Postgres extension"`, `"CREATE EXTENSION"`, `"pg extension"`, `filename:*.control PostgreSQL`, and recent release variants so the run is not limited to one search ranking.
- Cover at least the interval since the last successful run with a 24-hour overlap; when no prior run state is available, inspect the last seven days. Record source URLs and publication/release dates. Search results are discovery hints only—admission still requires exact upstream control/META/SQL and official documentation evidence.
- Deduplicate every candidate against `pgext.universe` by canonical name, package, repository, homepage, control URL, and PGXN URL before doing deep work. Existing entries, version-only updates, non-extension tools, mirrors, and forks without a distinct extension identity are not new intake.
- For multiple candidates, create a dated ledger under `tmp/` using the statuses in the Batch Execution and Tracking section. Process every clearly admissible candidate through Phases 0–4; leave ambiguous candidates blocked with attempted URLs and a concrete reason rather than inserting speculative metadata.
- If no new extension qualifies, make no database or file changes and report the time window, sources checked, candidate names, and why each was already present or rejected. If candidates are accepted, report exact rows/files/counts and all validation layers.
- A discovery run may update the local database and working tree through this SOP, but it must not commit, push, build packages, regenerate/publish the site, or publish repositories unless the automation prompt or user explicitly authorizes those additional layers.

### Daily Universe Propagation

The user authorized recurring database propagation on 2026-09-21 and expanded it on 2026-10-22 to include `pgext.doc`. After local validation, synchronize a fixed pair of `data.pgext.universe` and `data.pgext.doc` snapshots to all five destinations below. On 2026-10-22 the user also explicitly authorized the Center native publication, derived search/sitemap updates, and a restart of `pg.center` when changes require it, for this run and future runs. This does not authorize code deployment, site/package builds, commits, pushes, or importing unrelated catalog/business changes.

| Destination | Connection / runtime |
| --- | --- |
| PGEXT production | `ssh pg`, PostgreSQL socket `/var/run/postgresql:5432`, database `pgext`; running `pgext` service |
| PGWeb local | `/tmp:5432`, database `pgweb`; `/Users/vonng/pgsty/pgweb` |
| PGWeb production | `ssh pg`, database `pgweb`; `/data/app/pgsql.cc`, service `pgsql.cc` |
| Center local | `/tmp:5432`, database `center`; `/Users/vonng/pgsty/pg.center` |
| Center production | `ssh pg`, database `center`; Go service `pg.center`, currently `/data/app/pg.center-v2/current`, OS user `center2` |

- Local PGEXT uses authoritative `/tmp:5432 data`; do not invent a separate local `pgext` target. Reconfirm service checkout, database identity, schema/column contract, and connection each run. The retained `/data/app/pgweb`, `center_old`, and Django Center commands are not active destinations. For Center read systemd `WorkingDirectory`, `User`, and `ExecStart`, and current Go documentation; use its actual private runtime and maintenance environments (currently `/etc/pg.center-v2.env` and `/etc/pg.center-v2-maintenance.env`) without logging secrets.
- Validate/load local bilingual stubs with the intake SOP, then export both source tables in one consistent snapshot through the explicit socket. Require Universe to match `db/universe.csv` and docs to match the exact English/Chinese files, with one complete doc per canonical Universe ID/name. Inspect both tables in every target even without new intake; equality is a no-op, including local source reload and service restart.
- Before a changed target is written, take a current custom-format backup of both tables; Center also needs a consistent full database backup covering native receipts and derived publication state. Inspect archives, restore the affected schema/data to an unused local temporary database, and compare against target preflight. Preserve existing table OIDs, owners, ACLs, indexes, constraints, dependencies and sequences; sequences never move backwards.
- PGWeb Universe uses `tools/ext/sync_catalog.py` / `pgweb.ext.sync.import_snapshot`. PGEXT uses explicit-column staged upserts; PGEXT/PGWeb docs use guarded explicit-column upserts. Lock the affected tables, verify backup/source drift, dry-run then apply, updating only different rows. PGWeb `pgext.doc` replicas were explicitly restored on 2026-10-22; they store bilingual documentation without changing the existing link-based frontend or its search schema. Do not run obsolete removal migrations or discard these replicas based on historical no-doc guidance.
- Center must use its current Go native contract: freeze each target's complete native snapshot while changing only Universe/doc, and prove every other relation retains that target's content. Prepare native import, `knowledge.extension`, search generation and sitemap together; verify all source-head and receipt guards and complete rollback dry-run before publishing through `import-pgext --complete --publication ... --write`. Do not bypass native receipts with permanent direct SQL or old Django importers. A complete native transport is allowed only with the other catalog facts preserved, not copied from `data`. If ordinary `prepare-pgext` would recompute unrelated package facts or violate current types/permissions, use the native snapshot package in a scoped, rolled-back preparation as in the 2026-10-22 reference; do not change privileges or deploy application code merely to force preparation through.
- Do not automatically delete target-only rows, renumber name/ID conflicts, migrate mismatched schemas, or overwrite concurrent target changes. Record the exact discrepancy and stop the affected target; preserve completed-target evidence for retry.
- After import, compare every row/field and normalized hash of both tables with the source. On PGWeb, run only `manage.py index_docs --extensions` when Universe changed; a doc-only replica update needs no reindex. Check extension search names and unchanged non-extension content. On Center verify native receipt, projection, active search generation and unchanged other-domain/cloud documents; install the matching sitemap, switch only `CENTER_SITEMAP_DIR`, and restart only `pg.center` with its existing binary when required. This recurring restart is authorized; unchanged targets must not restart. Verify readiness, both-language doc APIs, extension details/search and sitemap. PGEXT/PGWeb use ordinary cache refresh without restart.
- The source synchronization scope is `pgext.universe` plus `pgext.doc`. Center's necessary derived projection/search/receipt/sitemap publication is included. Preserve `pgext.extension`, categories, package facts, counters and other business content; no unrelated refresh, code release or package publication.
- Record source coverage/local acceptance and per-target propagation separately under `tmp/`. Advance the discovery watermark only after complete source coverage and local acceptance; mark propagation complete only after every destination and application check passes. A local-only success is not full completion. Retry failed destinations against the latest validated source on the next run, and notify on a new intake/material update, completed drift repair, failure, or required decision; otherwise remain quiet.
- References: `tmp/universe_sync_20260921T024439Z/` for original Universe propagation, and `tmp/catalog_docs_sync_20261022T111414Z/` for paired snapshots, document replicas and native Center publication. When adapting helpers, use a new run directory and fresh counts/schema/cluster/service identity; never reuse old snapshots, target baselines, fixed counts or completion records.

## Extension Stub Documentation Workflow

Use this workflow whenever the user asks to create, refresh, complete, or audit extension usage documentation under `stub/`.

The versioned operational SOP is [docs/stub-documentation-sop.md](https://github.com/pgsty/pgext/blob/v1.9.1/docs/stub-documentation-sop.md). It covers bilingual format review, the shared Markdown checks, and safe generation. The 2026-10-04 CI regression was caused by fixing only generated website pages while the invalid source stubs remained; subsequent `pgext gen io` copied the original errors back. All such repairs must reach the source files in `stub/` and, when in scope, `stub-zh/`.

### Scope and Naming

- Process only the extensions named by the user. Do not opportunistically scan or rewrite unrelated stubs unless a full-catalog refresh was explicitly requested.
- Resolve the canonical PostgreSQL extension name before writing. Use the user-supplied target list plus repository metadata (`db/extension.csv` for the packaged baseline and the current universe metadata for broader catalog entries). The canonical extension name, not necessarily the package name, determines `stub/<extension>.md`; record package-to-extension mappings instead of guessing.
- English output goes only to `stub/<extension>.md` unless the user explicitly requests Chinese synchronization, invokes the End-to-End New Extension Intake SOP above, or requests generated site pages. Do not edit `stub-zh/`, `~/pgsty/pgext.cloud/content/e/`, catalog CSV/SQL, or package metadata as an unrelated side effect.
- Read an existing stub before refreshing it. For a version update, change only facts or examples with a material user-facing upstream delta. If there is no material change, leave the file intact and report `reviewed upstream <version>, no material stub delta`.
- Distinguish upstream feature changes from Pigsty packaging, rebuild, platform-matrix, or catalog-only changes.

### Research and Evidence

- Start with local metadata only to identify the canonical name, package mapping, version, repository, homepage, documentation, and control-file locations. Published stub prose must cite public upstream sources, not local CSV files or relative links such as `../db/extension.csv`.
- Inspect authoritative upstream material in this order: control and extension SQL files; the official README or relevant monorepo subdirectory; official documentation and project homepage; release notes/changelog for the target version; PGXN metadata; official vendor documentation for provider-only extensions.
- Treat catalog descriptions and comments as discovery hints, not sufficient evidence. Do not use third-party blogs, reposts, SEO pages, or AI summaries when an official source exists, and never invent an API, compatibility claim, configuration requirement, or version.
- In a multi-extension repository, verify the specific control/SQL subproject for the requested extension; do not copy repository-wide capabilities into every stub.
- Only document `shared_preload_libraries`, `LOAD`, restart behavior, dependencies, privileges, supported PostgreSQL versions, and GUCs when an authoritative source confirms them. For headless or `need_ddl=false` entries, do not fabricate `CREATE EXTENSION`. For vendor-only entries, document the actual platform and enablement boundary without inventing an open-source repository or SQL surface.
- When catalog and upstream versions differ, state the distinction only when it helps the reader and record it in the task note; do not silently change catalog data.

### Required English Stub Shape

Every English stub must satisfy the current `bin/stub_phaseb.py` document contract:

```markdown
## Usage

Sources:

- [Official README](https://...)
- [Official documentation](https://...)

Concise summary of what the extension does and its primary use cases.

### Core Workflow

...
```

- No front matter and no H1. The entire file has exactly one H2, spelled `## Usage`; all remaining headings are H3 or lower and all prose lives beneath that H2.
- `Sources:` must be the first content after `## Usage`, followed by a Markdown bullet list containing traceable official links. Prefer version/tag-specific links when documenting version-specific facts.
- Mention the canonical extension name verbatim. Open with a concise summary: what it does, when to use it, and the most important operational boundary.
- Cover the core workflow and use cases, then provide the smallest real SQL/configuration examples that make the feature understandable. Do not force SQL or `CREATE EXTENSION` examples where they do not apply.
- Add a compact, scannable index of important user-facing objects when applicable: types, functions, procedures, operators, index/access methods, views, GUCs, and helper commands. Explain key parameters or return behavior instead of dumping generated DDL.
- Include confirmed prerequisites, dependencies, preload/restart requirements, privileges, compatibility constraints, maintenance implications, and caveats that materially affect use.
- Keep package names, extension names, SQL, identifiers, operators, GUCs, and configuration values exactly spelled. Close all code fences and remove `TODO`, `TBD`, placeholders, and model disclaimers.
- Every opening code fence must carry an appropriate language: `sql`, `bash`, `ini`, `json`, `yaml`, or `text`. Use `text` for plans, result tables, terminal transcripts, CLI help, and signatures. Review both language files and preserve code bodies; do not blindly label every fence `sql`. Closing fences carry no language and must match the opening marker.
- Put blank lines before and after headings, use one marker space, remove stray prose trailing whitespace, and end files with a newline. Intentional two-space Markdown hard breaks and whitespace inside code bodies are preserved.
- Summarize rather than copy. Omit badges, CI instructions, sponsor/contribution text, routine source-build steps, verbose installation material, full changelogs, benchmarks presented as guarantees, and unrelated project history.

### Batch Execution and Tracking

- For a multi-extension batch, create a run-specific ledger under `tmp/`, for example `tmp/stub_refresh_<date>_master.md`, with at least: `package | extension | old | new | action | stub_path | status | owner | source_urls | note`.
- Use statuses `TODO`, `DOING`, `DONE`, `NEEDS_REVIEW`, `BLOCKED_NAME`, `BLOCKED_SOURCE`, and `DEFER_LARGE`. A blocked item must record attempted URLs and a concrete reason. Use `DEFER_LARGE` sparingly; complexity alone is not permission to skip a requested extension.
- For a scoped formatting audit, use `FORMAT_FIXED` and `NO_FORMAT_CHANGE` in the ledger. Record both source paths, issue types/lines, before/after hashes, and code-body/identifier preservation. These statuses do not claim upstream fact verification or full compliance of legacy document structure.
- When parallelizing a large batch, split ownership by disjoint stub files and keep extensions from the same monorepo together. Each writer owns only its assigned stubs and shard ledger; the coordinating agent merges status and performs final QA.
- Do not mark an item `DONE` merely because sources were found or a draft was written. `DONE` requires the target file to exist, the facts to be checked against upstream, the source URLs and version/caveat notes to be recorded, and the format checks to pass.

### Validation and Handoff

- Inspect the final diff for every in-scope stub and confirm no out-of-scope file was changed by this workflow.
- Run `go run . gen lint stub/<name>.md stub-zh/<name>.md` for the affected pair and `make check-stubs` for the complete bilingual corpus. These checks are required in addition to the existing pair/technical lint. Go CI executes the same shared validator. Invalid stubs cause site generators to return the source path and line number before writing the corresponding page; IO/CC batch generation preflights the selected corpus before any site writes.
- Fix formatting in the source stubs. Generated detail pages live in `~/pgsty/pgext.cloud/content/e/` for the static catalog and in `content/ext/e/` in the Pigsty documentation sites. Keep the entire bilingual pair in one batch where possible. For generator/validator changes, add a regression test proving that an invalid source is rejected and an existing valid output remains intact, then run `go test ./...`.
- When generation is authorized, stage a full catalog with `gen site -D <staging-site>`. For `gen cc` or `gen io`, pass the staging extension directory with `--output`. Run the target site's Markdown, Hugo, rendered-content, and internal-link checks. Keep source repair, DB load, generation, commit/push, deployment, and public verification distinct in the handoff.
- Check: no front matter/H1; exactly one `## Usage`; `Sources:` plus linked bullets immediately after it; canonical name present; balanced code fences; no placeholders; core use cases/examples and confirmed caveats covered.
- When a compatible Phase B run directory and manifest exist, run `python3 bin/stub_phaseb.py lint --run-dir <run-dir> --manifest <manifest> --name <extension>` and use `check` for the final batch gate. Otherwise perform equivalent focused checks and run `git diff --check`.
- Report completed, unchanged-after-review, blocked, and deferred items separately. State source/diff validation separately from any database load, generated-site build, commit, or publication; none of those later layers is implied by a stub edit.

## Git 内容与大文件规则

用户于 2026-10-10 明确的通用仓库规则：

- 仓库默认保存源代码、配置和必要的轻量文档、元数据。构建产物、可执行文件、软件包、容器/虚拟机镜像、下载压缩包、数据库导出和大体积原始数据默认不进入 Git；文本格式的数据大文件同样需要检查。
- 在工作树内下载或生成上述文件之前，先选择仓库外的制品/数据位置，或补上合理的 `.gitignore` 规则并验证实际路径已被忽略，防止暂存和代理恢复/差异快照将它们写入 Git 对象库。
- 暂存、提交前检查新增文件的大小、类型和 staged 文件列表，只加入本次需要的源文件；不得用强制添加绕过忽略规则。优先保留来源清单、校验值及可复现的下载/构建方法。
- 对二进制素材、数据集或生成文件是否应纳入版本控制拿不准时，先问用户，再暂存或提交；确需例外时也先取得用户明确指示。
- 本规则不授权删除已有文件、stash、恢复快照或改写 Git 历史。忽略规则不会清除已存在的 Git 对象，历史清理需要单独明确范围。
