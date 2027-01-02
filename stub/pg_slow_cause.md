## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/README.md)
- [pg_slow_cause.control](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/pg_slow_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/CHANGELOG.md)
- [pg_slow_cause--0.2.0.sql](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/pg_slow_cause--0.2.0.sql)
- [pg_slow_cause--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/pg_slow_cause--0.1.0--0.2.0.sql)

`pg_slow_cause` ranks bottlenecks in a supplied JSON query plan using node timings and row counts. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser. The extension itself needs no preload or restart.

```sql
CREATE EXTENSION pg_slow_cause;
SELECT rank, cause, node_type, certainty
FROM slow_cause($plan$
[{"Plan":{"Node Type":"Seq Scan","Relation Name":"orders",
  "Plan Rows":10,"Actual Rows":500,"Actual Loops":1,
  "Actual Startup Time":0.01,"Actual Total Time":4.2},
  "Planning Time":0.1,"Execution Time":4.3}]
$plan$::jsonb);
```

Replace the sample with one complete `EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON)` result. Collecting it executes the query. The analysis function only reads the supplied plan. It can flag row estimate errors and disk spills, but cannot infer other sessions’ locks. Grant `EXECUTE` on `slow_cause(jsonb, boolean)` and `slow_cause_text(jsonb, boolean)` to the reader.

### Saving and comparing plans in 0.2.0

After installing the new scripts, run `ALTER EXTENSION pg_slow_cause UPDATE TO '0.2.0'`. Use `slow_cause_save` with `keep_plan => false` to retain findings without saving plan text. `slow_cause_compare` accepts two JSON plans or two saved plan IDs. Limit access to plans because they can contain sensitive values. By default `slow_cause_prune()` clears plan text after seven days and removes analyses after 30 days.
