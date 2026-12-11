## Usage

Sources:

- [Official release source](https://github.com/brunolnetto/pg_conduit/releases/tag/v0.2.0)

- [README.md](https://github.com/brunolnetto/pg_conduit/blob/512803b728735bf61088913d5eb4201870ef9a1b/README.md)
- [pg_conduit.control](https://github.com/brunolnetto/pg_conduit/blob/512803b728735bf61088913d5eb4201870ef9a1b/pg_conduit.control)
- [Makefile](https://github.com/brunolnetto/pg_conduit/blob/512803b728735bf61088913d5eb4201870ef9a1b/Makefile)
- [First public release](https://github.com/brunolnetto/pg_conduit/releases/tag/v0.1.0)
- [README.md](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/README.md)
- [pg_conduit.control](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/pg_conduit.control)
- [META.json](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/META.json)
- [Makefile](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/Makefile)
- [build_extension.sh](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/scripts/build_extension.sh)
- [13_public_api.sql](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/engine/13_public_api.sql)
- [LICENSE](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/LICENSE)

`pg_conduit` 0.2.0 orchestrates SQL tasks as dependency graphs with retries, backfills and run telemetry. The release was tested on PostgreSQL 14–16 and generates the versioned install script through PGXS.

### Install and Validate a DAG

Install the extension files and run `CREATE EXTENSION` as a superuser. `CASCADE` installs the required `dblink` extension. The example assumes that `sales.refresh_day` is an existing task routine that accepts a date.

```sql
CREATE EXTENSION pg_conduit CASCADE;
SELECT conduit.validate_spec('{"name":"rollup","tasks":[{"task_name":"refresh","call_fn":"sales.refresh_day"}]}'::jsonb);
```

Submit the validated manifest with `conduit.deploy`. Start a run with `conduit.run`, backfill with `conduit.catchup`, and inspect task failures with `conduit.run_status`. Make task routines safe to retry for the same date and let the engine manage transactions.

### Scheduling and Worker Connections

Manual runs use no preload. Install and configure `pg_cron` in this database for schedules. Workers connect back to the same database with `dblink` and authenticate as the running role. Check worker authentication, routine privileges and connection limits before enabling parallel runs.

### Version 0.2.0

The public API is still testing and can change before 1.0. Upgrade only with no run in progress. The upgrade makes transient tables logged, migrates task-attempt history and backfills telemetry cubes; historical intermediate attempts cannot be reconstructed. Existing scheduled jobs are re-registered.

The release adds coordinator leases, timeline fencing and explicit orphan-run recovery through `conduit.recover_runs`. Read-only queries work on a standby, while writing routines reject it. Remote execution and multi-primary operation require the upstream topology configuration and separate operational validation. The documented upgrade and dump/restore tests cover PostgreSQL 14–16.
