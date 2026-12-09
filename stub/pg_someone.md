## Usage

Sources:

- [CHANGELOG.md](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/CHANGELOG.md)
- [README.md](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/README.md)
- [pg_someone.control](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/pg_someone.control)
- [pg_someone--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/sql/pg_someone--0.1.0--0.2.0.sql)
- [README.md](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/README.md)
- [pg_someone.control](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/pg_someone.control)
- [sql/pg_someone--0.1.0.sql](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/sql/pg_someone--0.1.0.sql)
- [src/pg_someone.c](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/src/pg_someone.c)
- [src/hooks.c](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/src/hooks.c)
- [src/phantom.c](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/src/phantom.c)
- [LICENSE](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/LICENSE)

`pg_someone` 0.2.0 is an experimental entertainment extension for PostgreSQL 14–19. It emits session-dependent notices, remembers answers and dropped tables, and can simulate another session. It is unsuitable for applications that require unaltered query results when its optional rewrite behavior is enabled.

### Enablement and interaction

The hooks must be loaded when a session starts. Add the library to the existing preload list. Shared preload requires a server restart and can start the phantom worker; session preload applies to new sessions and does not start that worker.

```ini
session_preload_libraries = 'pg_someone'
```

Install the SQL objects as a superuser in each intended database. The extension uses the fixed `someone` schema and is not relocatable.

```sql
CREATE EXTENSION pg_someone;
SET someone.allow_rewrite = off;
SET someone.allow_refusal = off;
SELECT someone.apologize();
SELECT someone.offer('milk');
```

Questions accept an answer in a comment on the following statement. `someone.answers` and `someone.offerings` store per-user history with row-level policies; `someone.graves` is shared. These tables are included in extension configuration dumps.

### Configuration

`someone.intensity` ranges from 0 to 3, with default 1. `someone.only_interactive` defaults to on and restricts behavior to application names beginning with `psql`. `someone.seed` defaults to 0 for random behavior; a fixed seed supports reproducible tests.

`someone.allow_rewrite` and `someone.allow_refusal` default to off. Enabling the first may reduce a top-level SELECT limit or add a result column; enabling the second may refuse dropping or truncating an attached table. Do not enable them on a production workload.

`someone.phantom` defaults to on and `someone.phantom_database` to `postgres`; both need a restart. The worker requires shared preload. Its reported query and transaction state are theatrical: it opens no transaction or snapshot, but its real database connection can prevent operations requiring exclusive database access. An absent target database causes retries and logged errors.

### Operational boundaries

The worker appears in activity monitoring with backend type `someone` and restarts after termination. Filter that backend type when interpreting monitoring. Ordinary writes are not rewritten. Internal catalog work uses subtransactions; read-only transactions receive messages without history writes. Superuser-only testing controls can force behavior or a clock value; leave them unset outside deliberate tests.

### Changes in 0.2.0

`someone.you` and `someone.diary` expose recorded activity. `someone.goodbye()` quiets the effect for 24 hours. Keep this experimental module away from workloads that need quiet sessions or stable query behavior. Replace the preload library, restart and run `ALTER EXTENSION pg_someone UPDATE` in each enabled database.
