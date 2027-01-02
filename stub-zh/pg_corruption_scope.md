## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/CHANGELOG.md)
- [pg_corruption_scope.control](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/pg_corruption_scope.control)
- [pg_corruption_scope--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/pg_corruption_scope--0.1.0--0.2.0.sql)
- [pg_corruption_scope--0.2.0.sql](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/pg_corruption_scope--0.2.0.sql)
- [README.md](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/README.md)
- [pg_corruption_scope.control](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/pg_corruption_scope.control)
- [INSTALL.md](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/CHANGELOG.md)
- [pg_corruption_scope--0.1.0.sql](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/pg_corruption_scope--0.1.0.sql)

`pg_corruption_scope` 汇总 PostgreSQL 14–19 的校验和失败、已记录的损坏及核验覆盖情况。安装 SQL 文件后，由超级用户在待检查的各数据库中执行以下语句。无需预加载或重启。

```sql
CREATE EXTENSION pg_corruption_scope;
SELECT * FROM corruption_scope();
```

汇总函数只读取已有证据。要主动核验，在同一数据库安装 `amcheck`，并将检查函数的执行权限限制在指定的运维角色。`corruption_scope_check` 记录目标关系与关联对象的检查结果。应预估 I/O 和锁开销。`not established` 表示无法得出结论。扩展不会修复数据。

### 0.2.0 的变化

用 `corruption_scope_collation_risk()` 列出受排序规则版本变更影响的索引。安排重建前，先核对索引与表中的数据。B 树索引项缺失与页面读取失败都可能返回 `XX001`，新版报告会区分这两种情况。执行 `REINDEX` 前先排查排序规则变更和误标为 `IMMUTABLE` 的函数。
