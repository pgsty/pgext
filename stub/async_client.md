## Usage

Sources:

- [README.md](https://api.pgxn.org/src/async/async-5.0.0/README.md)
- [META.json](https://api.pgxn.org/src/async/async-5.0.0/META.json)
- [LICENSE](https://api.pgxn.org/src/async/async-5.0.0/LICENSE)
- [async_client.control](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/client/async_client.control)
- [async_client--5.0.sql](https://api.pgxn.org/src/async/async-5.0.0/dist/extension/client/async_client--5.0.sql)

`async_client` is the client half of the PGXN `async` distribution. It installs the SQL client in the application database while the central orchestration database holds the queue. Distribution 5.0.0 installs SQL version 5.0.

### Connect the Client

```sql
CREATE EXTENSION async_client CASCADE;
```

### Transaction Boundary

Install as a superuser on PostgreSQL 16 or later in a database separate from the server installation. It requires `dblink` and uses the fixed `async` schema. Set the orchestration database connection with `async.server()`, then submit through `async.push_tasks()` or finish work through `async.finish()`. Restrict access to the configured connection and use a dedicated remote role.

Forwarded submissions commit on the orchestration database independently of a rollback in the client database. The client needs no preload or restart. It does not run `async.main()` locally.
