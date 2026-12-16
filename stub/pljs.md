## Usage

Sources:

- [PGSTY 1.0.7 RPM for PG18 on EL9](https://repo.pigsty.io/yum/pgsql/el9.x86_64/pljs_18-1.0.7-1PGSTY.el9.x86_64.rpm)
- [PGDG DEB packages](https://apt.postgresql.org/pub/repos/apt/pool/main/p/pljs/)
- [README.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/README.md)
- [pljs.control](https://api.pgxn.org/src/pljs/pljs-1.0.7/pljs.control)
- [pljs.sql](https://api.pgxn.org/src/pljs/pljs-1.0.7/pljs.sql)
- [Makefile](https://api.pgxn.org/src/pljs/pljs-1.0.7/Makefile)
- [FUNCTIONS.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/docs/FUNCTIONS.md)
- [TYPES.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/docs/TYPES.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/docs/CHANGELOG.md)
- [pljs.c](https://api.pgxn.org/src/pljs/pljs-1.0.7/src/pljs.c)

`pljs` 1.0.7 runs PostgreSQL functions in the QuickJS JavaScript engine. The upstream README describes PostgreSQL 14 and later; PostgreSQL 19 support was added in 1.0.6, and 1.0.7 extends the test matrix to 14 and 15. Review the conversion changes below before upgrading existing functions.

### Create Functions

A superuser installs the extension into `pg_catalog`. It creates a trusted procedural language; the extension itself still requires superuser installation and is not relocatable. No shared preload is required.

```sql
CREATE EXTENSION pljs;
CREATE FUNCTION js_add(a integer, b integer) RETURNS integer
LANGUAGE pljs AS $$ return a + b; $$;
SELECT js_add(1, 2);
DO $$ pljs.elog(NOTICE, "Hello, World!"); $$ LANGUAGE pljs;
SELECT pljs_version();
```

Functions use ordinary PostgreSQL privileges. `pljs_info()` returns runtime memory information, but the installation SQL revokes its PUBLIC permission; grant it only where appropriate.

### SQL Access and Resources

`pljs.execute(sql, args)` executes SQL with positional parameters and returns result rows or the affected-row count. `pljs.prepare(sql, types)` creates a reusable plan; call `plan.free()` when finished. A plan also supports `plan.cursor(args)`, with `fetch()`, `move()` and `close()` on the cursor.

```sql
CREATE FUNCTION js_lookup(value integer) RETURNS integer
LANGUAGE pljs AS $$
    var plan = pljs.prepare('SELECT $1::integer + 1 AS result', ['integer']);
    try {
        return plan.execute([value])[0].result;
    } finally {
        plan.free();
    }
$$;
SELECT js_lookup(41);
```

`pljs.subtransaction(callback)` runs a callback in a subtransaction, allowing JavaScript to catch its PostgreSQL errors. In 1.0.6 caught PostgreSQL errors expose `e.sqlstate`; rethrowing the caught object preserves that SQLSTATE. Cursor errors and errors from `pljs.return_next()` can be caught without silently tearing down the outer SPI connection.

### Additional Interfaces

`pljs.return_next(row)` emits rows from a set-returning function. Return objects must match the declared result columns. `pljs.find_function(name)` resolves another PLJS function subject to execution permission. `pljs.elog(level, message)` emits PostgreSQL messages. Trigger functions receive the trigger context and can execute SQL in 1.0.6. Window functions use `pljs.get_window_object()` for partition positions, row counts, peer comparisons, argument access and partition-local state.

### Configuration

The versioned implementation defines `pljs.execution_timeout` in seconds: default 300, range 1–65536, user-settable. `pljs.memory_limit` is a superuser setting in MB: default 512, range 64–3096; changing it updates an initialized runtime. `pljs.start_proc` names a function invoked when the user's JavaScript context is initialized, subject to execution permission. These are session/server settings; memory limits should be considered per backend, not as a cluster-wide budget.

### 1.0.6 Upgrade Boundaries

The release fixes cursor and memory safety failures, Linux crashes in `localeCompare()` and `normalize()`, composite set-returning results, trigger SQL access and variadic argument forwarding. Replace sessions still using the old library after installing the release. Verify the loaded version with `pljs_version()`; the source Makefile generates a fresh installation SQL script, so do not assume it provides an arbitrary SQL upgrade path.

Review existing JavaScript for these behavior changes:

- `bytea` arrives as `Uint8Array`, preserving arbitrary bytes. Code that treated it as UTF-8 text must convert deliberately.
- `int8` arrives as `BigInt`. Convert it explicitly before returning JSON, since ordinary JSON serialization rejects `BigInt`.
- Types without dedicated converters use their own text I/O. Enums, `money` and OID aliases can now arrive as strings; cast an OID alias to `oid` in SQL when a numeric OID is required.
- Domains follow their base conversions and enforce constraints. A domain over JSON now supplies a parsed value, and a domain over boolean supplies a boolean. Type modifiers are checked on returned composite/trigger columns.

Test affected functions and stored data conversions before replacing an older installation; fixing a converter does not repair data previously altered by it.


### Version 1.0.7

Version 1.0.7 fixes issues in 1.0.6, improves big-endian handling and adds PostgreSQL 14/15 to the test matrix. Retest affected conversions and replace sessions that still use the old library.

The PGSTY and PGDG 1.0.7 packages include `pljs--1.0.7.sql` for new installations. They omit the upgrade script from 1.0.6. Check for an update path before planning an in-place upgrade. An empty result means PostgreSQL has no path between these versions. Preserve existing PL/JS functions and their dependencies.

```sql
SELECT p.path
FROM pg_available_extensions AS a
CROSS JOIN LATERAL pg_extension_update_paths(a.name) AS p
WHERE a.name = 'pljs'
  AND p.source = '1.0.6' AND p.target = '1.0.7'
  AND p.path IS NOT NULL;
```
