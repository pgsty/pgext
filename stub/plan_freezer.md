## Usage

Sources:

- [README.md](https://github.com/danolivo/plan_freezer/blob/091ef59903a142da85cf7328215efcd7ef320109/README.md)
- [plan_freezer.control](https://github.com/danolivo/plan_freezer/blob/091ef59903a142da85cf7328215efcd7ef320109/plan_freezer.control)
- [plan_freezer--0.1.sql](https://github.com/danolivo/plan_freezer/blob/091ef59903a142da85cf7328215efcd7ef320109/plan_freezer--0.1.sql)

`plan_freezer` is an experimental PostgreSQL 19 extension for reproducing a plan across changes in planner settings. In a test cluster, add `plan_freezer` to `shared_preload_libraries`, enable `compute_query_id` and `plan_freezer.enable`, then restart. Install as a superuser. Use one session to register the template and run the matching query.

```sql
CREATE EXTENSION plan_freezer;
CREATE TABLE pf_sample AS SELECT generate_series(1, 30) AS x;
CREATE INDEX ON pf_sample (x);
ANALYZE pf_sample;
CREATE TEMP TABLE pf_ids AS
  SELECT * FROM plan_freezer_track('SELECT count(*) FROM pf_sample WHERE x < $1', 'int');
SELECT count(*) FROM pf_sample WHERE x < 12;
SELECT plan_freezer_freeze(queryid, template_id) FROM pf_ids;
EXPLAIN SELECT count(*) FROM pf_sample WHERE x < 15;
SELECT plan_freezer_drop(queryid, template_id) FROM pf_ids;
```

Inspect the plan before freezing it. `plan_freezer_freeze` saves the last matching plan to shared storage and disk. Check its Boolean result and inspect `EXPLAIN`. A plan chosen for a selective value can perform poorly for other inputs. Prepared statements with a null parameter still use normal planning. The final call removes the stored plan.
