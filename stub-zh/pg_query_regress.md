## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/CHANGELOG.md)
- [pg_query_regress.control](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/pg_query_regress.control)
- [pg_query_regress--0.2.0--0.3.0.sql](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/pg_query_regress--0.2.0--0.3.0.sql)
- [pg_query_regress--0.3.0.sql](https://api.pgxn.org/src/pg_query_regress/pg_query_regress-0.3.0/pg_query_regress--0.3.0.sql)
- [README.md](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/README.md)
- [pg_query_regress.control](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/pg_query_regress.control)
- [INSTALL.md](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/CHANGELOG.md)
- [pg_query_regress--0.2.0.sql](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/pg_query_regress--0.2.0.sql)
- [pg_query_regress--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_query_regress/blob/2b1372923cce711660c68a494ebe7d06e29741c2/pg_query_regress--0.1.0--0.2.0.sql)

`pg_query_regress` 比较语句统计快照，找出平均耗时上升的查询并按新增总耗时排序。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份执行示例。扩展本身无需预加载或重启。

先预加载 `pg_stat_statements`，预加载列表有变动时重启服务，并在目标库启用该扩展。

```sql
CREATE EXTENSION pg_query_regress;
SELECT query_regress_sample();
```

运行一天有代表性的工作负载后，再采集一次快照并比较。

```sql
SELECT query_regress_sample();
SELECT * FROM query_regress_text(interval '1 day', 2.0);
```

通过外部调度定期执行 `query_regress_sample()`，至少保留两份覆盖所选窗口且可比较的快照。示例筛选每次调用平均耗时达到基线两倍的语句。注意统计重置的影响。读取者需要 `EXECUTE` 和历史表的读取权限。仅向必要角色授予写权限和查询文本访问权限。

### 升级到 0.2.0

安装新文件后，从 0.1.0 升级时执行 `ALTER EXTENSION pg_query_regress UPDATE TO '0.2.0'`。升级修正函数搜索路径，保留已有授权。用 `query_regress_spill(window, factor)` 按临时文件用量增幅排列查询，与执行耗时排名分开检查。

### 0.3.0 的变化

部署前调用 `query_regress_mark(label)` 保存带标签的快照。部署后运行一段时间再采集快照，用 `query_regress_since(label, factor)` 将最近一次采样与标记的基线比较。调用者需要比较函数和 `query_regress()` 的 `EXECUTE` 权限，以及 `query_regress_mark` 表的 `SELECT` 权限。标记不会阻止清理任务删除基线快照。
