## Usage

Sources:

- [docs/README.md](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/docs/README.md)
- [crates/core/pg_wspd.control](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/crates/core/pg_wspd.control)
- [Cargo.toml](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/Cargo.toml)
- [crates/core/Cargo.toml](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/crates/core/Cargo.toml)
- [crates/core/src/lib.rs](https://github.com/youyuanwu/pg_wspd/blob/bc474ec949720abe3e6ca3b355792071d123bfde/crates/core/src/lib.rs)

`pg_wspd` measures WAL writes, flushes and recovery reads. Use the project’s PostgreSQL 19 fork and matching module on a disposable cluster. Add `pg_wspd` to `shared_preload_libraries` and restart without the C test provider. Preloading registers the provider cluster-wide. A superuser enables its SQL diagnostics in each database.

```sql
CREATE EXTENSION pg_wspd;
SELECT * FROM pg_wspd_wal_stats();
SELECT * FROM pg_wspd_recovery_stats();
```

Compare `logical_bytes` with `physical_bytes` to account for page rewrites. Counters reset when shared memory is recreated. In recovery statistics, `insert_lsn` records the chosen restart position. Live writes and crash recovery continue to use native WAL. These measurements cannot establish external durability.
