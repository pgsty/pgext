## Usage

Sources:

- [Release](https://github.com/jonatas/spiral/releases/tag/v0.0.1)
- [README.md](https://github.com/jonatas/spiral/blob/v0.0.1/README.md)
- [spiral.control](https://github.com/jonatas/spiral/blob/v0.0.1/spiral.control)
- [Cargo.toml](https://github.com/jonatas/spiral/blob/v0.0.1/Cargo.toml)
- [sql/spiral.sql](https://github.com/jonatas/spiral/blob/v0.0.1/sql/spiral.sql)
- [src/lib.rs](https://github.com/jonatas/spiral/blob/v0.0.1/src/lib.rs)

`spiral` 0.0.1 is an experimental time-series extension for incremental rollups. The tagged build targets PostgreSQL 18. It stores rollup definitions and changed intervals in the `spiral` schema and can refresh rollups over just the dirty time segments.

### Enable the Hooks

Add `spiral` to `shared_preload_libraries` and restart the server before using the hooks or autonomous refresh. Install the extension as a superuser.

```sql
CREATE EXTENSION spiral;
SHOW spiral.worker_enabled;
```

In the upstream workflow, define a time-series table with `spiral.frames` and `spiral.tenant`. Column annotations select aggregate strategies. Inspect the generated rollup and use `spiral_refresh` for an explicit refresh. The `spiral.worker_enabled` setting controls autonomous refresh and `spiral.max_workers` limits its concurrency.

### Storage and Restore

Both metadata and rollups depend on the configured data layout. If you use the optional external binary storage, back it up separately or materialize it into a normal table before `pg_dump`. Test restoration of the rollups and their dependent objects on the same release.
