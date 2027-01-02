## Usage

Sources:

- [pg_pure--0.1--0.2.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure--0.1--0.2.sql)
- [README.md](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/README.md)
- [pg_pure.control](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure.control)
- [pg_pureu.control](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pureu.control)
- [pg_pure--0.1.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure--0.1.sql)
- [pg_pureu--0.1.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pureu--0.1.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/CHANGELOG.md)

`pg_pure` provides the Pure procedural language and SPI access on PostgreSQL 17–19. Distribution 0.12.2 uses SQL version 0.2. Only a superuser may install this non-relocatable extension.

### Core Workflow

```sql
CREATE EXTENSION pg_pure;
CREATE FUNCTION pure_factorial(n int) RETURNS numeric
LANGUAGE pg_pure AS $$ foldl (*) 1L (1..n) $$;
SELECT pure_factorial(30);
```

PostgreSQL marks the language as trusted. Grant `USAGE` only to roles you trust with the server process.

### Types and Database Access

Scalar values include integer, floating point, numeric, boolean and text. SQL NULL is represented by `sql::null`. Exact `numeric` values use Pure big integers or rationals; use big integers for intermediate arithmetic that can exceed machine range.

`float8[]` maps to a dense Pure double matrix: a one-dimensional array becomes a row vector and a two-dimensional array becomes a matrix. NULL elements and arrays of more than two dimensions are rejected. `sql::query`, `sql::exec`, `sql::notice` and `sql::warning` provide database access and messages; database failures become `sql::error`. Parameterized SPI and set-returning functions are supported; DML triggers are supported from 0.11.0. Do not interpolate untrusted values into SQL strings.

### Sandbox and Modules

Safe mode refuses `extern`, inline C, `eval`/`evalcmd`, arbitrary native or non-allowlisted `using`, and dangerous prelude operations. Trusted and untrusted languages use separate backend-local interpreters. The untrusted sibling `pg_pureu` retains native-code capability and must remain restricted to superusers.

The DBA chooses modules through `pg_pure.using`, whose default is `math`. For the compiled GSL Cholesky solver in 0.6.0, install the matching Pure module and preload/allowlist it through the setting:

```ini
pg_pure.using = 'math gsl::linalg'
```

A trusted body may call `gsl::linalg::cholesky_solve` directly after this setup. A namespaced `using gsl::linalg` inside a trusted body is still rejected by libpure's module-path check; use the DBA-managed setting.

### Runtime and Upgrade

Both languages load the `pg_pure` library. Optional `shared_preload_libraries` loading requires a restart, but upstream measurements show that postmaster warmup does not remove a forked backend's first-call initialization cost; connection pooling avoids repeatedly paying that cost. The required libpure fork hides its LLVM symbols, so the earlier instruction to disable PostgreSQL JIT is obsolete. Deploy matching extension and libpure files, and replace processes that loaded older libraries. Distribution 0.6.0 does not change SQL version 0.1, so that version alone cannot identify the installed library.

### Distribution 0.6.0

Version 0.6.0 adds parameter arrays to `sql::query` and `sql::exec`, binding Pure values through SPI instead of interpolating them into SQL text. It also supports `RETURNS SETOF` scalar or array results from a Pure list or a body-bounded lazy stream. A `LIMIT` outside the function does not bound an unbounded stream, so bound the stream in the Pure body. The trusted language remains non-relocatable and uses the DBA module allowlist.


### Distribution 0.7.0

`bytea` maps to a Pure integer row matrix, preserving arbitrary binary data including NUL bytes; elements outside 0..255 raise an error. Domain arguments and results use their base types while enforcing domain constraints. The preceding 0.6.1 patch fixes numeric precision, sign and scale conversion. Version 0.6.2 rejects trusted bodies and DO blocks that escape their single-expression wrapper and leak rules into another function in the same backend. Deploy the corrected library and replace old sessions; SQL version remains 0.1.

### Distribution 0.8.0

Distribution 0.8.0 retains SQL version 0.1 and adds tested `mpfr`, `dict` and `rational` modules. In the untrusted language a body may use `using mpfr;`; in the trusted language the DBA must allow the module through `pg_pure.using`. Modules still require the matching upstream library installation. The release does not promote `csv`, `xml`, `stllib` or `glpk` to the tested set. Library replacement and session recycling remain necessary because the unchanged SQL version does not identify the loaded implementation.

### Distribution 0.9.0

SQL version remains 0.1. Parameterized `sql::query` and `sql::exec` now transparently cache up to 128 plans per backend, keyed by SQL text and inferred parameter types. PostgreSQL revalidates plans when referenced objects, search path or role change. The API is unchanged; replace loaded libraries through the existing session/restart procedure.

### Call-Scoped Streaming in 0.10.0

`sql::stream` returns a lazy Pure list backed by an SPI cursor, fetching rows in batches as consumed. It accepts a query or a query with parameters. The stream is valid only inside the function call that opened it; forcing it after the call returns raises `sql::error`. It is not a holdable cursor for later SQL statements. The SQL extension version remains 0.1.

### DML Triggers and Distribution 0.12.0

Distribution 0.12.0 keeps SQL version 0.1. Since 0.11.0, functions returning `trigger` support row and statement DML triggers. Bodies receive `new`, `old` and `tg`; absent rows use `sql::null`. A BEFORE-row trigger returns a record to replace named columns, or `sql::null` to skip the operation. AFTER and statement triggers ignore the return value. Event triggers and procedure transaction control remain unsupported.

Version 0.12.0 fixes a use-after-free while reporting result-conversion errors. Install the matching library and recycle sessions that loaded the old implementation; the unchanged SQL version alone cannot identify the installed distribution.

### Distribution 0.12.1

The Nix flake now builds and runs both language regression suites for PostgreSQL 17, 18 and 19 with server JIT enabled. This is build support, not a claim of package availability in every repository. Set the server's `PURELIB` to the installed module directory for modules such as `gsl::linalg`; the prelude alone does not need it. The flake does not run the TAP suite. SQL version remains 0.1.

### Upgrade to SQL 0.2

Install the matching patched `libpure` build specified by distribution 0.12.2. Run `ALTER EXTENSION pg_pure UPDATE` to revoke language usage from `PUBLIC`. Review explicit grants separately. Safe mode cannot isolate hostile code.
