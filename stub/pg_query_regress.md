## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/CHANGELOG.md)
- [pg_query_regress.control](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/pg_query_regress.control)
- [pg_query_regress--0.2.0--0.3.0.sql](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/pg_query_regress--0.2.0--0.3.0.sql)
- [pg_query_regress--0.3.0.sql](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/pg_query_regress--0.3.0.sql)
- [README.md](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/README.md)
- [pg_query_regress.control](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/pg_query_regress.control)
- [INSTALL.md](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/CHANGELOG.md)
- [pg_query_regress--0.2.0.sql](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/pg_query_regress--0.2.0.sql)
- [pg_query_regress--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/pg_query_regress--0.1.0--0.2.0.sql)

`pg_query_regress` compares statement snapshots to find queries with higher mean latency and rank their added runtime. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser. The extension itself needs no preload or restart.

First preload `pg_stat_statements`, restart if the preload list changed and enable that extension in the database.

```sql
CREATE EXTENSION pg_query_regress;
SELECT query_regress_sample();
```

After a day of representative workload, take another sample and compare the snapshots.

```sql
SELECT query_regress_sample();
SELECT * FROM query_regress_text(interval '1 day', 2.0);
```

Schedule `query_regress_sample()` externally. Retain at least two comparable snapshots spanning the requested window. The example flags mean time per call at least twice its baseline. Check for statistics resets. Grant `EXECUTE` and history read access to readers. Restrict writes and access to query text to the roles that need them.

### Upgrade to 0.2.0

After installing the new files, upgrade from 0.1.0 with `ALTER EXTENSION pg_query_regress UPDATE TO '0.2.0'`. The update fixes the function search path and preserves grants. Use `query_regress_spill(window, factor)` to rank queries by growth in temporary file usage. Check this ranking separately from execution time.

### Changes in 0.3.0

Call `query_regress_mark(label)` before a deployment to take a named snapshot. Take a fresh snapshot after the workload runs, then use `query_regress_since(label, factor)` to compare the latest sample with the mark. The caller needs `EXECUTE` on the comparison function and `query_regress()` plus `SELECT` on `query_regress_mark`. Pruning can remove the baseline even while its mark exists.
