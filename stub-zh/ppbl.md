## 用法

来源：

- [README.md](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/README.md)
- [loader/ppbl.control](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/loader/ppbl.control)
- [loader/ppbl--0.11.0.sql](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/loader/ppbl--0.11.0.sql)
- [docs/usage.md](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/docs/usage.md)

`pg_parallel_bulkload` 0.11.0 提供 PostgreSQL 19 的 `ppbl` 扩展，可并行转换输入、直接写表并构建 B 树索引。本版可独立运行。面向 PostgreSQL 18 的旧版 0.8.0 依赖 `pg_bulkload`。

请由数据库管理员使用一次性测试表。准备一个支持随机定位的 Zstandard 文件，内容为无表头的两行 CSV 数据 `1,alpha` 和 `2,beta`。服务器必须能读取该绝对路径。

```sql
CREATE EXTENSION ppbl;
CREATE TABLE import_rows (id bigint PRIMARY KEY, label text NOT NULL);
SELECT count, parse_errors FROM ppbl.load(ARRAY[
  'INPUT=/srv/import/rows.csv.seek.zst', 'OUTPUT=import_rows',
  'TYPE=CSV', 'WRITER=DIRECT', 'PARALLEL_WORKERS=4'
]);
SELECT * FROM import_rows ORDER BY id;
```

预期导入两行，解析错误为零。`PARALLEL_WORKERS` 控制装载并发度。中断装载的自动恢复功能仍在开发中。重试前先检查目标表与索引。
