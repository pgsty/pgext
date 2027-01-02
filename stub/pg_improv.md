## Usage

Sources:

- [pg_improv--0.15.0--0.15.1.sql](https://api.pgxn.org/src/pg_improv/pg_improv-0.15.1/crates/pg_improv/sql/pg_improv--0.15.0--0.15.1.sql)
- [Release changelog](https://api.pgxn.org/src/pg_improv/pg_improv-0.15.1/CHANGELOG.md)

- [Official source](https://api.pgxn.org/src/pg_improv/pg_improv-0.15.1/crates/pg_improv/README.md)
- [Official source](https://api.pgxn.org/src/pg_improv/pg_improv-0.15.1/crates/pg_improv/pg_improv.control)
- [Official source](https://api.pgxn.org/src/pg_improv/pg_improv-0.15.1/crates/pg_improv/Cargo.toml)
- [SQL update](https://api.pgxn.org/src/pg_improv/pg_improv-0.15.1/crates/pg_improv/sql/pg_improv--0.13.0--0.14.0.sql)

`pg_improv` 0.15.1 binds PostgreSQL tables to multidimensional models, evaluates formulas and materializes results. It supports PostgreSQL 15–19 and requires superuser installation. This example uses manual synchronization, which works without preloading the library.

### Core Workflow

```sql
CREATE EXTENSION pg_improv;
CREATE TABLE sales (quarter text, price float8, qty float8);
INSERT INTO sales VALUES ('Q1', 10, 100), ('Q2', 12, 200);
SELECT improv.create_model('plan');
SELECT improv.set_sync_mode('plan', 'manual');
SELECT improv.bind_category('plan', 'Time', 'sales', 'quarter');
SELECT improv.bind_measure('plan', 'Price', 'sales', 'price');
SELECT improv.bind_measure('plan', 'Quantity', 'sales', 'qty');
SELECT improv.define('plan', 'Revenue = Price * Quantity');
SELECT improv.recalc('plan');
SELECT * FROM improv_plan.revenue;
SELECT * FROM improv.status('plan');
```

Bind categories before their measures. Duplicate coordinates require an explicit aggregate; null values do not create model cells. Result tables live in a model-specific schema. `improv.define` accepts `replace => true` to replace a formula, and `improv.recalc` returns the number of changed result rows.

### Synchronization Modes

`improv.set_sync_mode` chooses manual, trigger, commit or logical synchronization. Trigger mode works without preloading; commit mode needs session or server preloading. The default logical mode needs `shared_preload_libraries`, a server restart, `wal_level=logical` and the appropriate `improv.database` worker setting. Logical results arrive asynchronously; use explicit recalculation when a transaction must immediately see current results.

Monitor `improv.status` and cap retained WAL with `max_slot_wal_keep_size`. Logical replication slots can retain WAL while a worker stalls. Binding tables can create publications and change replica identity; account for those effects before enabling logical mode.

### Formula and Maintenance Boundaries

The `improv` language supports scalar formulas as well as model expressions, but not arbitrary SQL calls or external I/O. Formula errors normally become null; `improv.raise_errors` changes that policy. Numeric values and large integers pass through floating-point evaluation, so precision beyond 2^53 needs care. `improv.max_cells` limits loaded input cells.

Back up model definitions and result state with database dumps and rehearse restoration; logical mode needs a fresh slot and recomputation after restore. Library upgrades require restarting preloaded processes and updating the extension SQL. Model computation is distinct from an application transaction's source-of-truth tables.

### Model Access Policies in 0.13.0

Models execute with their owner's privileges. Grant `improv_user` to model creators and give them the required source-table privileges. Version 0.13.0 adds Cedar policies through `improv.set_policies`, inspection through `improv.policies`, and decision explanations through `improv.explain_access`.

```sql
SELECT * FROM improv.policies('plan');
SELECT * FROM improv.explain_access('plan', 'Read');
```

Grant `improv_reader` (or `improv_user`) to restricted users and separately grant access to result tables. Policies filter result rows and the `improv.categories`, `improv.items`, `improv.measures` and `improv.cells` functions. Superusers, the owner and roles allowed to act as the owner bypass these policies. A model without policies retains its ordinary grant behavior; configured policies deny by default, and invalid policies deny access to restricted users.

Derived values are calculated over all owner-visible inputs before filtering. Hiding an input does not remove its contribution from an allowed total. Model policies do not restrict direct access to source tables. Permitted cell edits and policy changes are recorded in `improv.policy_audit`; rejected operations are logged by the server. Review grants and totals before exposing a model.

### Upgrading to 0.14.0

Install matching files and restart PostgreSQL when the library is preloaded, then update each database:

```sql
ALTER EXTENSION pg_improv UPDATE TO '0.14.0';
```

The 0.13.0-to-0.14.0 SQL update only records the extension version. The library fix makes the logical-sync worker consistently report a model owner's REVOKE with the owner and affected columns instead of failing later with a bare permission error. Install matching files, restart preloaded processes, and update each database; rehearse this operation with model backups. Other 0.14 changes concern Improv clients, servers, TLS and the GUI rather than the pg_improv SQL API.

### PostgreSQL 19

Release 0.15.0 adds PostgreSQL 19 builds and tests, including a PostgreSQL 18-to-19 upgrade check. Desktop, Android and DuckDB additions in the same distribution are separate from the PostgreSQL extension's SQL workflow.

### Recheck models after 0.15.1

Run `ALTER EXTENSION pg_improv UPDATE` and restart. If writers use different `DateStyle` or `TimeZone` settings, run `improv.recalc` once for each affected `trigger` or `commit` model. For partitioned tables, reapply `improv.set_sync_mode('<model>', 'trigger')` to each trigger model. Recheck totals for formulas over missing cells.
