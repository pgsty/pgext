## Usage

Sources:

- [README.md](https://api.pgxn.org/src/plpgsql_check/plpgsql_check-2.12.2/README.md)
- [plpgsql_check.control](https://api.pgxn.org/src/plpgsql_check/plpgsql_check-2.12.2/plpgsql_check.control)
- [plpgsql_check--2.12.sql](https://api.pgxn.org/src/plpgsql_check/plpgsql_check-2.12.2/plpgsql_check--2.12.sql)
- [v2.12.2 release](https://github.com/okbob/plpgsql_check/releases/tag/v2.12.2)
- [sql/plpgsql_check_stmtwalk.sql](https://github.com/okbob/plpgsql_check/blob/fe945c992c945635c12f31920771ff27fcc39cae/sql/plpgsql_check_stmtwalk.sql)
- [2.11.3 distribution](https://pgxn.org/dist/plpgsql_check/2.11.3/)

- [2.11.3 source](https://api.pgxn.org/src/plpgsql_check/plpgsql_check-2.11.3/README.md)
- [2.11.3 source](https://api.pgxn.org/src/plpgsql_check/plpgsql_check-2.11.3/plpgsql_check.control)
- [Installation SQL](https://api.pgxn.org/src/plpgsql_check/plpgsql_check-2.11.3/plpgsql_check--2.11.sql)

- [README.md](https://github.com/okbob/plpgsql_check/blob/9a5c0ec4babebd5eb8e0db104c54f7ddb43fcc07/README.md)
- [Control](https://github.com/okbob/plpgsql_check/blob/9a5c0ec4babebd5eb8e0db104c54f7ddb43fcc07/plpgsql_check.control)
- [Release](https://github.com/okbob/plpgsql_check/releases/tag/v2.10.16)
- [Changes](https://github.com/okbob/plpgsql_check/compare/2.10.15...v2.10.16)

`plpgsql_check` is a PL/pgSQL checker, linter, profiler, tracer, and coverage tool. It analyzes PL/pgSQL function bodies with PostgreSQL's own parser and executor infrastructure, so many problems that would otherwise appear only at runtime can be found during development or CI.

Upstream distribution 2.12.2 installs SQL extension version `2.12`. The README covers PostgreSQL 14–20, including development targets; this is not a binary-package availability claim.

```sql
CREATE EXTENSION IF NOT EXISTS plpgsql_check;
```

### Check a Function

```sql
SELECT *
FROM plpgsql_check_function('public.refresh_totals()');

SELECT *
FROM plpgsql_check_function('public.refresh_totals(int, text)', fatal_errors := false);
```

The table-returning variant is easier to filter, store, or use in CI output:

```sql
SELECT functionid, lineno, statement, sqlstate, message, level
FROM plpgsql_check_function_tb('public.refresh_totals()');
```

Output formats include text, JSON, and XML:

```sql
SELECT * FROM plpgsql_check_function('fx()', format := 'text');
SELECT * FROM plpgsql_check_function('fx()', format := 'json');
SELECT * FROM plpgsql_check_function('fx()', format := 'xml');
```

### Trigger Functions

Trigger functions need the relation they operate on:

```sql
SELECT *
FROM plpgsql_check_function('public.audit_trigger()', 'public.accounts');

SELECT *
FROM plpgsql_check_function(
  'public.audit_trigger()',
  'public.accounts',
  newtable := 'new_rows',
  oldtable := 'old_rows'
);
```

### Warning Levels

```sql
SELECT *
FROM plpgsql_check_function(
  'fx()',
  extra_warnings         := true,
  performance_warnings   := true,
  security_warnings      := true,
  compatibility_warnings := true
);
```

- `extra_warnings` covers missing returns, dead code, shadowed variables, and unused arguments.
- `performance_warnings` covers hidden casts, type modifiers, and patterns that can block index usage.
- `security_warnings` includes dynamic SQL and SQL-injection risk checks.
- `compatibility_warnings` reports obsolete or version-sensitive PL/pgSQL patterns.

### Batch Checks

```sql
SELECT n.nspname, p.proname, c.*
FROM pg_catalog.pg_namespace n
JOIN pg_catalog.pg_proc p ON p.pronamespace = n.oid
JOIN pg_catalog.pg_language l ON l.oid = p.prolang
CROSS JOIN LATERAL plpgsql_check_function_tb(p.oid) AS c
WHERE l.lanname = 'plpgsql'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema');
```

Use this pattern in migration pipelines to catch changed dependencies, dropped columns, unsafe casts, and PL/pgSQL mistakes before release.

### Passive Checking

Passive mode checks functions when they start. It is useful in development and preproduction, but it adds overhead.

```sql
LOAD 'plpgsql_check';
SET plpgsql_check.mode = 'fresh_start';
```

Common settings:

```text
plpgsql_check.mode = disabled | by_function | fresh_start | every_start
plpgsql_check.fatal_errors = yes | no
plpgsql_check.show_nonperformance_warnings = false
plpgsql_check.show_performance_warnings = false
```

### Profiler

```sql
SELECT plpgsql_check_profiler(true);

SELECT public.refresh_totals();

SELECT lineno, exec_stmts, total_time, avg_time, source
FROM plpgsql_profiler_function_tb('public.refresh_totals()');

SELECT stmtid, parent_stmtid, lineno, exec_stmts, stmtname
FROM plpgsql_profiler_function_statements_tb('public.refresh_totals()');

SELECT * FROM plpgsql_profiler_functions_all();
SELECT plpgsql_profiler_reset_all();
```

For shared profiler statistics and reliable early initialization, preload `plpgsql` before `plpgsql_check`:

```ini
shared_preload_libraries = 'plpgsql,plpgsql_check'
```

Without shared preload, profiler data is limited to the active session.

### Tracer and Coverage

Tracing emits notices for function and statement entry/exit and can expose variable values. It is disabled by default and must be enabled by a superuser-controlled setting.

```sql
SET plpgsql_check.enable_tracer = on;
SELECT plpgsql_check_tracer(true, 'terse');

SELECT * FROM plpgsql_coverage_statements('public.refresh_totals()');
SELECT * FROM plpgsql_coverage_branches('public.refresh_totals()');
```

### Pragmas

Use pragma calls inside functions to describe dynamic SQL, temporary tables, inferred record types, or local check settings:

```sql
CREATE OR REPLACE FUNCTION fx(anyelement) RETURNS text AS $$
DECLARE
  r record;
BEGIN
  PERFORM plpgsql_check_pragma('type: r (id int, processed bool)');
  RETURN $1::text;
END;
$$ LANGUAGE plpgsql;
```

Version 2.10 adds `plpgsql_make_pragma(regprocedure)`, which plans temporary-table creation without executing it and returns table pragmas that can be supplied to a check. Release 2.10.2 expands this to additional `CREATE TABLE` statement forms:

```sql
SELECT *
FROM plpgsql_check_function(
  'public.refresh_stage()'::regprocedure,
  pragmas => ARRAY(
    SELECT plpgsql_make_pragma('public.refresh_stage()'::regprocedure)
  )
);
```

### Caveats

- `plpgsql_check` requires `plpgsql`.
- Preloading is optional for active checks, but required for shared profiler storage and robust tracer/profiler initialization.
- Tracer output can include function arguments and local variable values; do not enable it broadly on sensitive production workloads.
- The checker cannot perfectly understand every dynamic SQL string. Use pragmas to document expected dynamic objects and reduce false positives.
- Releases 2.10.2 and 2.10.3 fixed possible crashes in composite-parameter analysis and in coverage or profiler reports for functions with polymorphic arguments. Version 2.10.16 retains those earlier fixes and corrects further false alarms.

The distribution META labels the license BSD, while its shipped LICENSE contains the MIT text; the catalog follows the shipped license file.

### Changes in 2.10.16

Dynamic-SQL query IDs in profiler reports are now disabled by default. Enable `plpgsql_check.profiler_show_dynquery_query_id` only when needed. This release also improves format-string and polymorphic-type checking and fixes plan-retention and retry leaks. Branch coverage distinguishes failure while evaluating an IF/ELSIF condition from entering the implicit ELSE branch.

```sql
SET plpgsql_check.profiler_show_dynquery_query_id = on;
```

That historical patch retains SQL version `2.10` and does not itself require an extension migration. Reconnect sessions using the old library; shared-preloaded installations require a restart. Rehearse upgrades before changing a live server.

### 2.10.16 Correction

Distribution 2.10.16 keeps SQL extension version 2.10 and fixes access to composite-variable tuple descriptors in passive mode. This is an upstream library release; it does not assert that a matching binary package is available.


### 2.11.0 Upgrade

Distribution 2.11.3 used SQL extension version `2.11`. It adds warnings for labels in pure expressions and security checks for assigned SEARCH_PATH values, and fixes false positives. This distribution supplies installation SQL but no `ALTER EXTENSION UPDATE` migration scripts. When moving from `2.10`, review dependent objects and rehearse extension recreation; do not assume an in-place update exists or blindly use `DROP ... CASCADE`. After replacing the library, reconnect sessions that loaded it; shared-preloaded instances require a restart.

### Distribution 2.11.3

Distribution 2.11.3 fixes a possible crash while checking functions. The SQL extension remains `2.11`; install the matching library and reconnect affected sessions, restarting when it is shared-preloaded. There is no SQL upgrade to 2.11.3 and no package-version change implied here.

### Distribution 2.12.1

This release installs SQL version `2.12`, supports PostgreSQL 14–20 per upstream, and adds the tabular branch profiler `plpgsql_profiler_function_branches_tb`. The distribution ships the installation script for SQL 2.12 only. When moving from SQL 2.11, review dependent objects and test extension recreation on a copy.

### Distribution 2.12.2

This release fixes a spurious performance warning for a `SELECT INTO` that reads from a common table expression. When reviewing a previous report, rerun `plpgsql_check_function()` with `performance_warnings` enabled after loading the updated library. The SQL extension version remains `2.12`.
