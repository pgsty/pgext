## Usage

Sources:

- [README.md](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/README.md)
- [pg_stat_columns.control](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/pg_stat_columns.control)
- [pg_stat_columns--0.9.sql](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/pg_stat_columns--0.9.sql)
- [LICENSE](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/LICENSE)

Collects per-column statement and row statistics on PostgreSQL 19.

### Enable and Use

```sql
CREATE EXTENSION pg_stat_columns;
SELECT * FROM pg_stat_columns LIMIT 10;
```

Add `pg_stat_columns` to `shared_preload_libraries` and restart before enabling it. The preview tracks `SELECT`, `INSERT` and `UPDATE` activity. Use `pg_stat_columns_info()` to inspect capacity. At `pg_stat_columns.max` it skips new columns while continuing to count existing entries. `pg_stat_columns_all` is available to `pg_read_all_stats`.
