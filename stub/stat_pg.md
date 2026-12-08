## Usage

Sources:

- [README.md](https://github.com/jefflunt/stat_pg/blob/7079c3f5bdac219da4f6fad4041fd8367d1cd30d/README.md)
- [stat_pg.control](https://github.com/jefflunt/stat_pg/blob/7079c3f5bdac219da4f6fad4041fd8367d1cd30d/stat_pg.control)
- [Cargo.toml](https://github.com/jefflunt/stat_pg/blob/7079c3f5bdac219da4f6fad4041fd8367d1cd30d/Cargo.toml)
- [lib.rs](https://github.com/jefflunt/stat_pg/blob/7079c3f5bdac219da4f6fad4041fd8367d1cd30d/src/lib.rs)
- [LICENSE](https://github.com/jefflunt/stat_pg/blob/7079c3f5bdac219da4f6fad4041fd8367d1cd30d/LICENSE)

`stat_pg` 0.5.0 receives metrics over TCP and aggregates them into PostgreSQL tables. The source declares build targets for PostgreSQL 13–19. Add `stat_pg` to `shared_preload_libraries` and restart to start the worker. Install the extension as a superuser in the database selected by `stat_pg.database`.

### Inspect the Aggregates

```sql
CREATE EXTENSION stat_pg;
SELECT * FROM stat_pg_secs LIMIT 10;
```

Set `stat_pg.user` to the worker's database role. Configure the listener with `stat_pg.bind_address` and `stat_pg.port`, and restrict access to trusted metric producers. The worker flushes data into one database. `stat_pg.flush_interval` controls the write interval and `stat_pg.aggregate_secs` controls per-second rows. Keep an appropriate retention policy for the aggregation tables.
