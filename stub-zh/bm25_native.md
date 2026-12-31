## 用法

来源：

- [1.1.0 升级说明](https://github.com/pgexperts/pgx-bm25/releases/tag/v1.1.0)
- [README.md](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/README.md)
- [bm25_native--1.0.sql](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/bm25_native--1.0.sql)
- [Makefile](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/Makefile)
- [bm25_native.control](https://github.com/pgexperts/pgx-bm25/blob/v1.1.0/bm25_native.control)

`bm25_native` 提供原生全文检索索引和 BM25 排序，索引存储在 PostgreSQL 索引页中，通过常规 WAL 与清理机制维护。v1.1.0 支持 PostgreSQL 17–19，安装的 SQL 扩展版本为 1.0。

1.1.0 新增 `tokenizer = 'cjk'`，支持中日韩双字分词，并更改了磁盘格式和标准分词器。先在所有节点更新库文件，再对 **全部已有的** `bm25_native` 索引执行 `REINDEX`，完成后恢复正常读写。SQL 版本仍为 1.0。

### 核心用法

```sql
CREATE EXTENSION bm25_native;
CREATE TABLE bm25_demo (id integer PRIMARY KEY, body text);
INSERT INTO bm25_demo VALUES (1, 'quick fox'), (2, 'quiet database');
CREATE INDEX ON bm25_demo USING bm25_native (body);
SELECT id, bm25_score(ctid) AS score
FROM bm25_demo
WHERE body @@@ 'quick fox'
ORDER BY body &@@ 'quick fox'
LIMIT 10;
```

### 运行边界

应将 `@@@` 匹配条件与 `&@@` 排序一起使用，才能进行索引 top-k 检索；仅排序不会得到有用的排序索引扫描。`bm25_score` 读取当前排序扫描的分数；涉及多个扫描或分区子表时，应使用限定查询的重载，必要时再限定表身份。JSONB 查询构造函数包括 `bm25_term`、`bm25_boolean`、`bm25_phrase`、`bm25_wildcard` 和 `bm25_boost`。多列索引匹配与标量过滤的语义可能不同，行安全策略也可能触发这种差异；不支持的字段限定或短语过滤会报错。安装需要超级用户权限，安装后不能迁移模式。升级索引前应遵循对应版本的磁盘格式兼容与维护说明。
