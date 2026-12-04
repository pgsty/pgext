## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/README.md)
- [Cargo.toml](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/Cargo.toml)
- [pg_later.control](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/pg_later.control)
- [api.rs](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/api.rs)
- [bgw.rs](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/bgw.rs)
- [guc.rs](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/guc.rs)
- [util.rs](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/util.rs)

`pg_later` 0.5.0 runs SQL asynchronously through `pgmq` queues and returns a job ID for later result retrieval. The 0.5.0 source has PostgreSQL 15–19 build features; earlier releases supported older majors.

### Configuration

The library requires `shared_preload_libraries` and a PostgreSQL restart. Append `pg_later` to the existing list. Configure the worker's database connection explicitly: it chooses `pglater.host`, then `PGLATER_SOCKET_URL`, then `DATABASE_URL`. Socket settings use a URL with query parameters for host, port, user and database.

```ini
shared_preload_libraries = 'pg_later'
pglater.host = 'postgresql:///?host=/tmp&port=5432&user=pglater_worker&dbname=app'
```

Provision the worker role and its authentication separately, with only the permissions needed for queued statements and queues. Jobs run using that connection, not the submitting session's role. Extension creation requires a superuser, and `pgmq` must be available. Initialize the queues in the worker's configured database.

### Getting Started

Initialize the extension's backend:

```sql
CREATE EXTENSION pg_later CASCADE;
SELECT pglater.init();
```

Execute a SQL query now:

```sql
SELECT pglater.exec(
  'SELECT * FROM pg_available_extensions ORDER BY name LIMIT 2'
) AS job_id;
```

```text
 job_id
--------
     1
```

Come back at some later time, and retrieve the results by providing the job id:

```sql
SELECT pglater.fetch_results(1);
```

```json
{
  "query": "select * from pg_available_extensions order by name limit 2",
  "job_id": 1,
  "result": [
    {
      "name": "adminpack",
      "comment": "administrative functions for PostgreSQL",
      "default_version": "2.1",
      "installed_version": null
    },
    {
      "name": "amcheck",
      "comment": "functions for verifying relation integrity",
      "default_version": "1.3",
      "installed_version": null
    }
  ],
  "status": "success"
}
```


### API and Operational Boundaries

- `pglater.exec(query, delay, validate)` returns the queue message ID. Delay defaults to zero seconds; validation defaults to true and checks parsing, not authorization or safety.
- `pglater.fetch_results(job_id)` returns JSON when a result exists and NULL while no result is available. Inspect its status to distinguish successful and failed jobs.
- `pglater.init` creates the job and result queues. The worker archives processed jobs, including reported query failures; this is not automatic SQL retry.
- Job SQL is logged, and result rows are materialized into JSON. Restrict queue access and avoid placing secrets in submitted statements. This worker API does not preserve the caller's transaction or session state.
