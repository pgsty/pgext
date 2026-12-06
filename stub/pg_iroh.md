## Usage

Sources:

- [README.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/README.md)
- [pg_iroh.control](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/pg_iroh.control)
- [sql/pg_iroh--0.1.3.sql](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/sql/pg_iroh--0.1.3.sql)
- [docs/configuration.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/configuration.md)
- [docs/authentication-operations.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/authentication-operations.md)
- [docs/relay-metrics.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/relay-metrics.md)
- [docs/releases.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/releases.md)

`pg_iroh` 0.1.3 supervises a Rust helper that carries PostgreSQL connections over Iroh. This is an experimental source revision without a published release. The main setup targets PostgreSQL18 on Linux/glibc; documented PG16/17 artifact smoke checks do not establish production qualification.

### Enable the Transport

Provision the server key and a peer-policy file owned by the PostgreSQL OS user, with restrictive permissions. An empty peer policy admits nobody. Append the library to the existing preload list, configure the matching helper and restart PostgreSQL:

```ini
shared_preload_libraries = 'pg_iroh'
pg_iroh.enabled = on
pg_iroh.helper_path = '/usr/lib/postgresql/18/bin/pg-iroh'
pg_iroh.key_file = '/var/lib/pg-iroh/server.key'
pg_iroh.peer_policy_file = '/var/lib/pg-iroh/peers'
pg_iroh.relay_urls = 'default'
```

The optional SQL extension installs diagnostics; it does not enable the transport. A database superuser can install and inspect them:

```sql
CREATE EXTENSION pg_iroh;
SELECT pg_iroh_version(), pg_iroh_ready();
SELECT generation, observed_at, available, stale,
       connections_accepted, bytes_to_backend, bytes_to_peer
FROM pg_iroh_stats();
```

### Authentication and Operations

`pg_iroh_ready()` reports startup readiness, not continuous database or relay health. `pg_iroh_stats()` exposes availability, freshness, traffic and rejection counters; a sample older than three seconds is stale. Execution of readiness and statistics functions is revoked from PUBLIC. Grant diagnostics only to appropriate monitoring roles.

Iroh peer admission and PostgreSQL authentication are separate. Configure PostgreSQL TLS, database credentials and a matching pg_hba.conf rule; the documented helper source address is 127.0.0.2. A permitted peer still needs a permitted database login. Retain certificate verification when using a local forwarding client.

All `pg_iroh.*` settings are administrator-only startup settings and require restart. The helper runs with the database OS account's privileges and is not a sandbox. Replace module and helper together during upgrades; protect and back up identity and policy files. Interrupted database sessions are errors to handle explicitly, not automatically retried SQL.
