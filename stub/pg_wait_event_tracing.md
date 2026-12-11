## Usage

Sources:

- [README.md](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/README.md)
- [pg_wait_event_tracing.control](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/pg_wait_event_tracing.control)
- [LICENSE](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/LICENSE)
- [pg_wait_event_tracing--1.0.sql](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/pg_wait_event_tracing--1.0.sql)
- [SOURCES.origin](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/SOURCES.origin)

`pg_wait_event_tracing` 1.0 requires the CF 6984 v18 core patch on PostgreSQL 20 development sources. Stock PostgreSQL 19 and unpatched PostgreSQL 20 are incompatible; the exact tested core revision is recorded in the upstream source-origin file.

### Enable Collection

Append the library to the existing preload list and restart the patched server, then install the SQL objects as an administrator. Session-only loading is rejected.

```ini
shared_preload_libraries = 'pg_wait_event_tracing'
```

```sql
CREATE EXTENSION pg_wait_event_tracing;
SET pg_wait_event_tracing.capture = 'stats';
SELECT pg_sleep(0.01);
SELECT * FROM pg_stat_wait_event_timing;
SELECT * FROM pg_stat_wait_event_totals;
```

### Statistics, Traces and Limits

Capture defaults to `off`; superusers select `stats` or `trace`. `pg_backend_wait_event_trace` exposes the current session ring and `pg_wait_event_trace_by_statement(procnumber)` aggregates by statement. `pg_wait_event_snapshot()` and `pg_wait_event_diff(a,b,include_idle)` compare instance totals; run `pg_wait_event_report(seconds,include_idle)` from a session with capture disabled.

Most views and trace readers require `pg_read_all_stats`. Global reset and orphan-ring cleanup functions require superuser rights. Resetting instance totals is not transactional. Totals restart from zero after server restart, and snapshots from different incarnations cannot be compared.

Views show drained records and can lag behind idle sessions. `pg_wait_event_tracing.drain_at_idle` can reduce that lag. Rings and buffers are bounded: inspect overflow counters, and size `pg_wait_event_tracing.trace_ring_size` and `pg_wait_event_tracing.max_tranches` before startup. Traces have statement-attribution ambiguities and are not a complete audit log.
