## Usage

Sources:

- [README.md](https://api.pgxn.org/src/async/async-5.0.0/README.md)
- [META.json](https://api.pgxn.org/src/async/async-5.0.0/META.json)
- [LICENSE](https://api.pgxn.org/src/async/async-5.0.0/LICENSE)
- [async.control](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/server/async.control)
- [async--5.0.sql](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/server/async--5.0.sql)

`async` queues SQL for deferred execution and runs it over asynchronous `dblink` connections. Install it in the orchestration database. PGXN distribution 5.0.0 installs SQL extension version 5.0. The scripts require PostgreSQL 16 or later; upstream tests 16 and 19.

### Queue and Run a Task

```sql
CREATE EXTENSION async CASCADE;
SELECT async.push_tasks(ARRAY[async.task('SELECT 1', 'SELF')]);
```

Start `CALL async.main()` from a separate session after verifying the `SELF` connection. The procedure runs continuously and a lock permits one orchestrator. An external supervisor or optional `pg_cron` can keep it running. It does not need a PostgreSQL preload or restart.

### Connections and Durability

The orchestration database owns the queue, task history and target configuration. If the default self connection cannot authenticate, set `async.self_connection_string` in the installing session. Do not save a password in a permanent database setting. Use dedicated target roles and restrict who can submit SQL.

Installation needs a superuser and the `async` schema is fixed. Ordinary `pg_dump` does not include extension-owned queue data by default; plan a separate export for configuration and history. Use `async_client` for submission from another database.
