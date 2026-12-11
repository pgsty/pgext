## Usage

Sources:

- [README.md](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/README.md)
- [extension/pgflight.control](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/extension/pgflight.control)
- [LICENSE](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/LICENSE)
- [extension/pgflight--1.0.sql](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/extension/pgflight--1.0.sql)
- [docker/postgres/Dockerfile](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/docker/postgres/Dockerfile)

`pgflight` 1.0 is the lock-telemetry extension inside the upstream migration laboratory. It exposes current lock waits through SPI; its SQL interface does not itself execute migrations or manage failover. The reference environment uses PostgreSQL 17.

### Inspect Lock Waits

```sql
CREATE EXTENSION pgflight;
SELECT pid, relation_name, mode, wait_seconds, blockers
FROM public.pgflight_lock_waits()
ORDER BY wait_seconds DESC;
```

Installation requires an administrator. Objects live in `public`, the extension is not relocatable, and no preload is required. Execution is revoked from `PUBLIC` and granted to `pg_monitor`; superusers retain access. The function is volatile and parallel unsafe.

The result reports waiting process IDs, relation names, lock modes, wait durations and blocking PIDs. A clear result is only a point-in-time observation: another session may acquire a conflicting lock immediately afterward. Apply migration lock and statement timeouts separately.
