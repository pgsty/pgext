## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/README.md)
- [pg_lag_cause.control](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/pg_lag_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/CHANGELOG.md)
- [pg_lag_cause--0.2.0.sql](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/pg_lag_cause--0.2.0.sql)
- [pg_lag_cause--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_lag_cause/blob/c8d030846830e72e7a7c4b3c09a6d8f7d277bc61/pg_lag_cause--0.1.0--0.2.0.sql)

`pg_lag_cause` ranks likely causes of physical replication lag using evidence from the local node. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser on the primary. The extension itself needs no preload or restart.

```sql
CREATE EXTENSION pg_lag_cause;
SELECT * FROM lag_cause_text();
```

Once the installation has replayed, run the same query on the standby. The primary shows senders and slots. The standby can show paused replay, recovery conflicts and blocking locks. Grant readers `EXECUTE` on the documented functions. Optional `pg_read_all_stats` reveals more session details. Check the node and confidence of each finding before acting on output from `lag_cause_command()`.

### Replay state in 0.2.0

Install the new scripts and run `ALTER EXTENSION pg_lag_cause UPDATE TO '0.2.0'` on the primary. Existing grants are preserved. The report distinguishes replay from an archive, a paused recovery and recovery conflicts. If a recovery target is set, `lag_cause_command()` withholds the resume command because resuming at the target can end recovery and promote the standby.
