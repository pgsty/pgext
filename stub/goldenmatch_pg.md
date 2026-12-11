## Usage

Sources:

- [README.md](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/README.md)
- [goldenmatch_pg.control](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/goldenmatch_pg.control)
- [Cargo.toml](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/Cargo.toml)
- [goldenmatch_pg--0.20.0.sql](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/sql/goldenmatch_pg--0.20.0.sql)
- [goldenmatch_pg--0.19.0--0.20.0.sql](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/sql/goldenmatch_pg--0.19.0--0.20.0.sql)

`goldenmatch_pg` version `0.20.0` exposes GoldenMatch entity-resolution, deduplication, record matching, profiling, validation, correction, and pipeline helpers in the fixed `goldenmatch` schema. Some scalar and graph kernels are native Rust; broader operations embed CPython and call the server-installed `goldenmatch` package.

### Safe scalar start

```sql
CREATE EXTENSION goldenmatch_pg;
SELECT goldenmatch.goldenmatch_score(
  'John Smith', 'Jon Smyth', 'jaro_winkler'
);
```

The documented runtime requires PostgreSQL 15–17, Python 3.11+, and a compatible `goldenmatch` Python package in the interpreter linked into PostgreSQL. Table/job functions read named relations and create or drop result state; identity/correction APIs can accept server-side database or memory paths. Matching scores are heuristic, not identity proof. Restrict operational and file-backed functions, audit dynamic identifiers and generated objects, pin both Rust and Python dependencies, and validate thresholds against labeled data with human review.

### 0.20.0 Source Contract

The reviewed PostgreSQL subproject at project tag v3.23.2 declares extension 0.20.0. Its 0.19.0-to-0.20.0 SQL is intentionally empty; that version step repairs a release-packaging failure. Do not substitute the monorepo version for the SQL extension version.

Current table operations can read common scalar column types through a columnar SPI path and fall back to JSON for other types. `gm_run` persists golden records, scored pairs and clusters from one engine run. When upgrading from 0.13.0, use the supplied intermediate SQL paths and test the actual linked Python environment and stored job results.
