## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/README.md)
- [pgbreaker.control](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/pgbreaker.control)
- [pgbreaker--0.1.0.sql](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/sql/pgbreaker--0.1.0.sql)
- [reference.md](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/docs/reference.md)
- [LICENSE](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/LICENSE)

`pgbreaker` 0.1.0 limits concurrency or query rate for matching query, database and role identifiers on PostgreSQL 14–18. The rule set lives in shared memory for the entire server instance. Add the library to the existing preload list and restart PostgreSQL before using the SQL interface.

### Observe a Rule Before Enforcing It

```ini
shared_preload_libraries = 'pgbreaker'
```

```sql
CREATE EXTENSION pgbreaker;
SELECT pgbreaker.set_rule(
  db_name => current_database(), role_name => 'app_reader',
  max_concurrency => 20, shadow => true
);
SELECT rule_id, active_count, shadows_total FROM pgbreaker.rules;
```

### Scope and Operations

Use an existing application role in the example. Only superusers can change rules. Members of `pg_read_all_stats` can inspect `pgbreaker.rules` and `pgbreaker.status`. Shadow mode counts would-be rejections; enforcement returns SQLSTATE `53P01`. Effective superusers and utility statements that do not enter the executor are exempt.

`pgbreaker.trip()` blocks future executions of a query identifier and `pgbreaker.remove_rule()` removes a rule. It does not cancel running queries. Changes take effect immediately and do not roll back with the calling transaction. Rules persist to a node-local file; check `pgbreaker.status` after changing them. Reload `pgbreaker.enabled` to bypass enforcement without a restart.
