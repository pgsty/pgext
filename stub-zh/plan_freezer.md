## 用法

来源：

- [README.md](https://github.com/danolivo/plan_freezer/blob/091ef59903a142da85cf7328215efcd7ef320109/README.md)
- [plan_freezer.control](https://github.com/danolivo/plan_freezer/blob/091ef59903a142da85cf7328215efcd7ef320109/plan_freezer.control)
- [plan_freezer--0.1.sql](https://github.com/danolivo/plan_freezer/blob/091ef59903a142da85cf7328215efcd7ef320109/plan_freezer--0.1.sql)

`plan_freezer` 是 PostgreSQL 19 的实验性扩展，可在优化器设置变化后复用选定的计划。在测试集群中将 `plan_freezer` 加入 `shared_preload_libraries`，启用 `compute_query_id` 和 `plan_freezer.enable` 后重启。以超级用户安装，在同一会话中注册模板并执行匹配的查询。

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

冻结前先检查计划。`plan_freezer_freeze` 将上次匹配的计划保存到共享存储和磁盘。检查其布尔返回值，并用 `EXPLAIN` 确认。针对少量命中行选出的计划在其他参数下可能很慢。预备语句包含空值参数时仍按常规方式生成计划。最后一次调用移除保存的计划。
