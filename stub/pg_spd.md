## Usage

Sources:

- [README.md](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/README.md)
- [crates/extension/pg_spd.control](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/crates/extension/pg_spd.control)
- [Cargo.toml](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/Cargo.toml)
- [crates/extension/Cargo.toml](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/crates/extension/Cargo.toml)
- [crates/extension/src/lib.rs](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/crates/extension/src/lib.rs)

`pg_spd` instruments page I/O on a dedicated tablespace. Use a disposable cluster with the project’s patched PostgreSQL 19 storage manager. Install the matching module, append `pg_spd` to `shared_preload_libraries`, leave `pg_spd.tablespace_oid` at zero and restart. As a superuser, enable the diagnostic functions and inspect the counters.

```sql
CREATE EXTENSION pg_spd;
SELECT * FROM pg_spd_smgr_stats() WHERE calls > 0;
```

Zero disables routing, so the query may return no rows. Set `pg_spd.tablespace_oid` to the actual OID of a dedicated user tablespace and restart before creating a test table there. Temporary relations bypass the adapter. The default adapter still uses native storage. Starting the separate SPDK service alone leaves routing unchanged.
