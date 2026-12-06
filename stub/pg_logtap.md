## Usage

Sources:

- [Release README](https://github.com/spa-28/pg_logtap/blob/f50db593bc7745deb87619b9b9dfd19135173320/README.md)
- [Extension control](https://github.com/spa-28/pg_logtap/blob/f50db593bc7745deb87619b9b9dfd19135173320/pg_logtap.control)
- [Install SQL](https://github.com/spa-28/pg_logtap/blob/f50db593bc7745deb87619b9b9dfd19135173320/sql/pg_logtap--0.6.2.sql)

`pg_logtap` captures PostgreSQL log events in a shared-memory ring and can deliver them to a configured collector. Upstream verified PostgreSQL 15 through 18.

### Enable and inspect

Append `pg_logtap` to the existing `shared_preload_libraries` list and restart PostgreSQL. Create its SQL objects as a superuser, then inspect delivery counters and recent events.

```sql
CREATE EXTENSION pg_logtap;
SELECT * FROM pg_logtap_delivery;
SELECT unnest(pg_logtap_dump(10));
```

`pg_monitor` can read delivery counters. Only the owner can execute `pg_logtap_dump` by default. Captured errors, queries and context can contain other sessions’ data. `log_min_messages` controls which messages reach the log.
