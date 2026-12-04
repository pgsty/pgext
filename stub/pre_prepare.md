## Usage

Sources:

- [README](https://github.com/dimitri/preprepare/blob/v0.10/README.asciidoc)
- [Control](https://github.com/dimitri/preprepare/blob/v0.10/pre_prepare.control)
- [SQL](https://github.com/dimitri/preprepare/blob/v0.10/pre_prepare.sql)
- [C source](https://github.com/dimitri/preprepare/blob/v0.10/pre_prepare.c)
- [Makefile](https://github.com/dimitri/preprepare/blob/v0.10/Makefile)
- [v0.10 release](https://github.com/dimitri/preprepare/releases/tag/v0.10)

`pre_prepare` prepares server-side SQL statements so clients can reuse them with `EXECUTE`. Upstream release 0.10 retains SQL extension version 0.4 and removes support for PostgreSQL older than 9.2. Prepared statements belong to each backend session.

### Setup

Create the extension as a superuser. Ordinary explicit calls need no preload or restart. Create the statement table and grant each intended caller permission to read it; its rows contain complete `PREPARE` statements.

```sql
CREATE EXTENSION pre_prepare;
CREATE SCHEMA preprepare;
CREATE TABLE preprepare.statements (name text PRIMARY KEY, statement text);
INSERT INTO preprepare.statements VALUES ('test', 'prepare test as select 1');
SET preprepare.relation = 'preprepare.statements';
SELECT prepare_all();
EXECUTE test;
```

### Functions

**`prepare_all()`** -- Prepare all statements from the configured relation:

```sql
SELECT prepare_all();
```

**`prepare_all('schema.table')`** -- Prepare statements from a specific table:

```sql
SELECT prepare_all('public.expensive_planning');
```

**`discard()`** -- Like `DISCARD ALL` but without `DEALLOCATE ALL` (preserves prepared statements):

```sql
SELECT discard();
```

### With PgBouncer

Set `connect_query` to auto-prepare on each server connection:

```ini
[databases]
foo = port=5432 connect_query='SELECT prepare_all();'
```

Avoid using `DISCARD ALL` as your `reset_query` (it would deallocate the prepared statements).

### Optional Connection Initialization

To prepare statements when a backend connects, configure `local_preload_libraries` with `pre_prepare`, set `preprepare.relation`, and enable `preprepare.at_init`. Preserve existing library entries. Reload configuration; the behavior applies to new sessions. This is optional and is not a requirement for explicit `prepare_all` calls.

An invalid stored statement during initialization can cause a FATAL connection error. Disable `preprepare.at_init` and reload before retrying. Limit writes to the statement table to trusted maintainers: preparation runs with the connecting role, and SQL is taken directly from that table. `discard` preserves prepared statements but still resets other session state; verify pooler behavior before using it as a reset command.
