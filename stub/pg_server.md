## Usage

Sources:

- [README.md](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/README.md)
- [DEV.md](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/DEV.md)
- [pg_server.control](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/pg_server.control)
- [Cargo.toml](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/Cargo.toml)
- [lib.rs](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/src/lib.rs)
- [worker.rs](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/src/worker.rs)

`pg_server` embeds an HTTP runtime in a PostgreSQL background worker. The reviewed source is version 0.1.0, with pgrx 0.20.1 and a documented PostgreSQL 17 development workflow. It is an experimental application runtime, with no verified license grant.

### Start the Worker

Install the matching library and create the database named `pg_server` before enabling preloading. The database name is fixed in the reviewed worker source. Preserve other preload entries and restart PostgreSQL:

```ini
shared_preload_libraries = 'pg_server'
```

The worker connects to that database and listens on loopback port 8080. Preloading starts the worker; the optional SQL greeting function is not its startup mechanism. Loading the library after server startup only emits a warning.

### Install the Application

In the `pg_server` database, apply the upstream application script with a role authorized to install its objects:

```text
\i db/site.sql
```

The script enables `pgcrypto` and creates the `site_code` and `site_data` schemas, routing functions, templates and application data structures. The worker calls `site_code.handle_request`; missing application objects produce HTTP errors. Changes to stored routes and templates take effect without recompiling the library.

```sql
SELECT method, pattern, handler_fn FROM site_code.routes ORDER BY priority, pattern;
SELECT pid, backend_type, datname FROM pg_stat_activity
WHERE backend_type = 'pg_server';
```

### Operational Boundary

The HTTP thread passes work back to the PostgreSQL worker for SPI access. Keep application code and database privileges under administrator control. The documented endpoint is local HTTP; it does not establish a public TLS or production authentication deployment. Back up both application schemas and review the upstream restore script before reapplying it. A missing database or occupied port prevents startup; fix that condition and restart the configured instance.
