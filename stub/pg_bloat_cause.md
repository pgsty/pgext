## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/README.md)
- [pg_bloat_cause.control](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/pg_bloat_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/CHANGELOG.md)
- [pg_bloat_cause--0.8.0.sql](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/pg_bloat_cause--0.8.0.sql)
- [pg_bloat_cause--0.7.2--0.8.0.sql](https://github.com/apjapj/pg_bloat_cause/blob/e0e7691337a575f5d5381721db0582454bd47176/pg_bloat_cause--0.7.2--0.8.0.sql)

`pg_bloat_cause` 0.8.0 diagnoses why dead rows are not being removed, using PostgreSQL catalog and statistics evidence. It is pure SQL, tested on PostgreSQL 14–19, with superuser installation and no preload or restart.

### Read a Diagnosis

```sql
CREATE EXTENSION pg_bloat_cause;
SELECT * FROM bloat_cause_text();
```

Findings distinguish pinned cleanup horizons, ineffective autovacuum and non-HOT update pressure. They are estimates and observations, not an exact physical bloat measurement. A logical slot's catalog_xmin holds catalog cleanup rather than automatically pinning ordinary user-table rows. Action helpers present commands for operator review and do not execute repairs.

### Permissions, History and Alerts

Readers need explicit view/function grants and pg_read_all_stats to inspect other sessions. Sampling, pruning and NOTIFY functions also need write permissions on their history and alert tables. An external scheduler must call them; no worker is installed. Capturing holder query text is opt-in and may retain secrets. Restore the relevant roles and grants with the extension's application history.

### Upgrade and review suggested actions

After installing the files, run `ALTER EXTENSION pg_bloat_cause UPDATE TO '0.8.0'` from 0.7.2. `bloat_cause_command()` only prints recommendations. It suggests `pg_cancel_backend()` for a running query. For a session idle in a transaction it may suggest `pg_terminate_backend()`, which disconnects the session and rolls back the open transaction. Recheck the session state and read `loses` first.

### Reclaiming space

Use `bloat_cause_reclaim(schema, table)` after resolving the cause. It returns a command for review. On PostgreSQL 19, a concurrent `REPACK` can make the table appear empty to transactions using an older snapshot. Read `loses` before deciding when to run it.
