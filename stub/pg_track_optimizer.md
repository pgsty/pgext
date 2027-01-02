## Usage

Sources:

- [README.md](https://github.com/danolivo/pg_track_optimizer/blob/9db1abae89bd7ac238d04b6cf5774b8a58f47384/README.md)
- [pg_track_optimizer.control](https://github.com/danolivo/pg_track_optimizer/blob/9db1abae89bd7ac238d04b6cf5774b8a58f47384/pg_track_optimizer.control)
- [pg_track_optimizer--0.9.2.sql](https://github.com/danolivo/pg_track_optimizer/blob/9db1abae89bd7ac238d04b6cf5774b8a58f47384/pg_track_optimizer--0.9.2.sql)
- [0.9.3](https://github.com/danolivo/pg_track_optimizer/blob/d697db76e6ca6f232f7b53da31313b36a5d26cac/README.md)
- [0.9.3 release](https://github.com/danolivo/pg_track_optimizer/releases/tag/v0.9.3)

`pg_track_optimizer` compares estimated rows with observed execution counts. For 0.9.2, append `pg_track_optimizer` to `shared_preload_libraries` and restart. As a superuser, install it in the target database. Run a representative workload before ranking queries by their average estimation error.

```sql
CREATE EXTENSION pg_track_optimizer;
SET pg_track_optimizer.mode = 'forced';
SELECT count(*) FROM pg_class WHERE relkind = 'r';
SELECT * FROM pg_track_optimizer_status;
SELECT queryid, avg_avg, nexecs
FROM pg_track_optimizer
ORDER BY avg_avg DESC NULLS LAST
LIMIT 10;
RESET pg_track_optimizer.mode;
```

`nexecs` shows the number of observations. Inspect the plan and workload before interpreting a high error as a performance problem. Query text can be sensitive. Restrict access to the statistics.

### Tracking and retention in 0.9.2

Tracking defaults to `disabled`. Use `forced` for a short diagnostic session. In `normal` mode, `pg_track_optimizer.log_min_error` selects plans above the configured error threshold. Review the cost and visibility of logged plans before enabling it widely.

With `pg_track_optimizer.auto_flush` enabled, a normal backend exit saves statistics. A superuser can save them explicitly with `pg_track_optimizer_flush()`. Export the history you need before using `pg_track_optimizer_reset()` to clear accumulated statistics.

### Testing release 0.9.3

This version requires PostgreSQL 17 or later. There is no in-place upgrade from 0.9.2. Export any history you need before replacing the library. Recreate the extension using the upstream procedure. Tracking starts over. Objects now live in `pgto`, so qualify references such as `pgto.pg_track_optimizer_status`. Review grants for monitoring roles.
