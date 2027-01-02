## 用法

来源：

- [README.md](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/README.md)
- [pg_slow_cause.control](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/pg_slow_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/CHANGELOG.md)
- [pg_slow_cause--0.2.0.sql](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/pg_slow_cause--0.2.0.sql)
- [pg_slow_cause--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_slow_cause/blob/0b45921e48ad8c1bea239bcf4f8a9ed465265e65/pg_slow_cause--0.1.0--0.2.0.sql)

`pg_slow_cause` 根据传入的 JSON 执行计划，按节点耗时和行数定位查询瓶颈。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份执行示例。扩展本身无需预加载或重启。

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

将示例数据换成一份完整的 `EXPLAIN (ANALYZE, BUFFERS, FORMAT JSON)` 结果。采集计划时会执行查询，分析函数只读取传入的计划，可识别行数估算偏差和落盘操作，无法判断其他会话持有的锁。给读取者授予 `slow_cause(jsonb, boolean)` 和 `slow_cause_text(jsonb, boolean)` 的 `EXECUTE` 权限。

### 在 0.2.0 中保存和比较计划

安装新脚本后执行 `ALTER EXTENSION pg_slow_cause UPDATE TO '0.2.0'`。调用 `slow_cause_save` 时设置 `keep_plan => false` 可以只保存诊断结果。`slow_cause_compare` 可比较两份 JSON 计划或两个已保存的计划 ID。计划中可能包含敏感值，应限制访问。`slow_cause_prune()` 默认在七天后清除计划正文，在 30 天后删除分析记录。
