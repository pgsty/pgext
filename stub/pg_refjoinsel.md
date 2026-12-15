## Usage

Sources:

- [README.md](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/README.md)
- [pg_refjoinsel.control](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/pg_refjoinsel.control)
- [pg_refjoinsel--1.0.sql](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/pg_refjoinsel--1.0.sql)
- [pg_refjoinsel.c](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/pg_refjoinsel.c)
- [LICENSE](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/LICENSE)

`pg_refjoinsel` 1.0 refines equality-join estimates by probing the most common values from one column against a suitable btree index on the other table during planning. It requires PostgreSQL 18 and a shared library, but no preload or server restart.

### Enable and Inspect

A superuser installs the extension and attaches it to a selected equality operator:

```sql
CREATE EXTENSION pg_refjoinsel;
SELECT pg_refjoinsel_attach('=(bytea,bytea)');
SELECT * FROM pg_refjoinsel_operators;
```

`pg_refjoinsel_attach(regoperator, with_restrict boolean DEFAULT false)` changes the operator with `ALTER OPERATOR` in this database. The operator must use the standard equality estimators; a distinct commutator is attached too. The default changes only join estimation. Enabling `with_restrict` also changes parameterized index-scan estimates, but disables extended-statistics use for that operator and changes estimation of `IN` and `ANY` conditions.

### Conditions and Settings

Exactly one side must have a most-common-values list. The other side needs a suitable nonpartial btree index; preceding index columns must be bound by constants or a small, completely enumerated set of join values. Keep statistics current with `ANALYZE`. RLS tables, security-barrier views and columns the querying user cannot fully read are excluded. Unsupported clauses fall back to normal estimates.

Session settings are `pg_refjoinsel.enable` (on), `pg_refjoinsel.max_probes` (32), `pg_refjoinsel.max_prefix_values` (4), `pg_refjoinsel.tail` (containment), and `pg_refjoinsel.trace` (off). Probe count and prefix combinations add planning I/O. The optional extrapolate tail model can underestimate when frequent values are atypical. Cached generic plans keep their original estimates; stale statistics, correlated filters and multi-column joins still limit accuracy.

### Removal, Replicas and Upgrades

Detach operators before removal:

```sql
SELECT pg_refjoinsel_detach('=(bytea,bytea)');
SELECT pg_refjoinsel_detach_all();
DROP EXTENSION pg_refjoinsel;
```

Attached built-in operators prevent extension removal even with `CASCADE`; cascading removal of attached user operators can remove their dependents. Physical replicas and physical restores need the same library because operator changes are replicated. Logical dumps and `pg_upgrade` do not preserve altered estimators of built-in operators: review and reattach them deliberately. Treat changes to widely used system-type equality operators with particular care.
