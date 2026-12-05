## Usage

Sources:

- [README.md](https://github.com/HexaCluster/pg_dbms_job/blob/v2.1/README.md)
- [pg_dbms_job.control](https://github.com/HexaCluster/pg_dbms_job/blob/v2.1/pg_dbms_job.control)
- [sql/pg_dbms_job--2.1.0.sql](https://github.com/HexaCluster/pg_dbms_job/blob/v2.1/sql/pg_dbms_job--2.1.0.sql)
- [updates/pg_dbms_job--2.0.0--2.1.0.sql](https://github.com/HexaCluster/pg_dbms_job/blob/v2.1/updates/pg_dbms_job--2.0.0--2.1.0.sql)
- [ChangeLog](https://github.com/HexaCluster/pg_dbms_job/blob/v2.1/ChangeLog)

`pg_dbms_job` 2.1.0 schedules SQL and PL/pgSQL jobs through an Oracle-style DBMS_JOB interface. It requires PostgreSQL 10 or later according to upstream documentation. Since 2.0, scheduling uses a PostgreSQL background worker; the old external scheduler command no longer describes this version.

### Enable the Scheduler

Install matching files, preserve other required preload entries, and configure the jobs database and scheduler role:

```ini
shared_preload_libraries = 'pg_dbms_job'
pg_dbms_job.database = 'jobs'
pg_dbms_job.username = 'jobs_owner'
pg_dbms_job.job_queue_interval = 5
pg_dbms_job.job_queue_processes = 10
pg_dbms_job.naptime = 100
```

Restart PostgreSQL after changing preload settings. In the configured database, a superuser installs the fixed, nonrelocatable schema:

```sql
CREATE EXTENSION pg_dbms_job;
```

The scheduler role must own the extension tables or be a superuser to bypass their row-level security, and must be able to assume job owners with SET ROLE. Configure authentication for its libpq LISTEN/NOTIFY connection; use protected password credentials rather than broadly enabling trust. Grant application roles only the necessary schema, table and routine privileges; the SQL script revokes PUBLIC access to the job interfaces.

### Submit and Inspect Jobs

The submit entry point is a function returning a bigint job ID. Its job text is wrapped in a PL/pgSQL block and must include a terminating semicolon. This example assumes an existing public.accounts table:

```sql
BEGIN;
SELECT dbms_job.submit(
  'ANALYZE public.accounts;',
  current_timestamp + interval '1 minute',
  'current_timestamp + ''1 day''::interval'
) AS job_id;
COMMIT;
SELECT * FROM dbms_job.all_jobs;
SELECT * FROM dbms_job.all_scheduler_job_run_details;
```

Omitting the date and interval requests immediate asynchronous execution after commit. A future date with a null interval schedules a one-shot job. A repeating interval is SQL text that must evaluate to a future timestamp. Jobs run with the submitting role and saved search path; job visibility is limited by row-level security. Submission is not proof of successful execution: inspect history and failures.

### Manage a Job

Use a real returned job ID for the following calls:

```sql
CALL dbms_job.broken(12345, true);
CALL dbms_job.next_date(12345, current_timestamp + interval '1 hour');
CALL dbms_job.what(12345, 'ANALYZE public.accounts;');
CALL dbms_job.broken(12345, false);
CALL dbms_job.run(12345);
CALL dbms_job.remove(12345);
```

The interval and change procedures adjust recurrence or multiple job attributes. Notification polling uses naptime in milliseconds; fallback queue polling uses job_queue_interval in seconds. Size job_queue_processes together with PostgreSQL background-worker capacity and the workload.

### Upgrade to 2.1.0

Version 2.1.0 fixes scheduler recovery after termination while the server remains running. The postmaster can restart the scheduler after its worker restart interval; server shutdown still stops it normally. Install matching library and SQL files, reload the preloaded library through a planned server restart, and use the supplied upgrade chain:

```sql
ALTER EXTENSION pg_dbms_job UPDATE TO '2.1.0';
```

Check scheduler activity and representative jobs after the upgrade, especially if the jobs database was dropped or the scheduler was terminated.
