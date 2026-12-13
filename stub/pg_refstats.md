## Usage

Sources:

- [README.md](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/README.md)
- [pg_refstats.control](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/pg_refstats.control)
- [pg_refstats--1.0.sql](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/pg_refstats--1.0.sql)
- [pg_refstats.c](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/pg_refstats.c)

`pg_refstats` creates extended statistics for paired 1C:Enterprise reference columns. It recognizes matching bytea columns ending in TRef and RRef, including case and underscore variants, on permanent and temporary tables. The reviewed source provides SQL version 1.0 and documents PostgreSQL 16–18.

### Enable and Backfill Statistics

Load `pg_refstats` in shared or session preload settings, preserving existing libraries. Shared preload needs a server restart; session preload takes effect on new connections. The hooks work without SQL installation, while creating the extension adds management helpers and ownership of statistics on permanent tables.

```sql
CREATE EXTENSION pg_refstats;
CREATE TABLE reference_demo (
  id bigint, object_tref bytea, object_rref bytea
);
SELECT * FROM pg_refstats_pairs('reference_demo');
SELECT pg_refstats_build('reference_demo');
ANALYZE reference_demo;
SELECT statname, columns, kinds FROM pg_refstats_objects;
```

New tables and newly completed pairs are handled automatically after their defining command. Existing tables can be processed with `pg_refstats_build_all()`. Statistics become useful after ANALYZE; this module does not continuously analyze tables.

### Controls and Boundaries

`pg_refstats.enable`, `pg_refstats.permanent_tables` and `pg_refstats.temp_tables` default on. `pg_refstats.kinds` defaults to dependencies and ndistinct; MCV is rejected. `pg_refstats_remove()` drops the marked statistics on permanent tables.

Installation requires a superuser. Manual construction requires table ownership; automatic work runs as the table owner. Automatic failures become warnings, while manual calls report errors. Existing statistics on exactly the same pair are skipped. Temporary objects belong to the session and are not attached to the extension; Tantor's in-memory temporary catalog disables this temporary-table path.

These statistics help restriction and grouping estimates, not join selectivity. Creation adds DDL and ANALYZE work. Inspect plans on the real workload rather than assuming every reference query improves.
