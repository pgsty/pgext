## 用法

来源：

- [README.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/README.md)
- [pg_cubelet.control](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/pg_cubelet/pg_cubelet.control)
- [Cargo.toml](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/pg_cubelet/Cargo.toml)
- [schema.sql](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/pg_cubelet/sql/schema.sql)
- [reference.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/docs/reference.md)
- [CHANGELOG.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/CHANGELOG.md)
- [runbook.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/docs/runbook.md)

`pg_cubelet` 从 `pg_pinecone` 分支独立开发，在 PostgreSQL 19 内执行本地向量检索。它先对数据聚类，使用压缩的 RaBitQ 编码打分，再根据原始向量对候选项重排。0.1.0 尚未正式发布，请在测试库使用。安装与服务器大版本匹配的两个库，再以超级用户启用扩展。

```sql
CREATE EXTENSION vector;
CREATE EXTENSION pg_cubelet;
CREATE TABLE items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO items VALUES (1, '[1,2,3]'), (2, '[4,5,6]'), (3, '[7,8,9]');
SELECT cubelet.create_index('items', 'embedding');
SELECT id FROM items ORDER BY embedding <=> '[1,2,4]' LIMIT 2;
SELECT * FROM cubelet.doctor();
```

示例使用余弦距离。小表仍可能选择顺序扫描。用有代表性的数据将结果与精确扫描对比，测量召回率。分布发生变化后，向 `cubelet.recalibrate` 传入索引名即可调整探测数量，无需重新构建倒排列表。

只有启用可选的后台维护进程时才需要将 `pg_cubelet` 加入 `shared_preload_libraries` 并重启服务器。升级前检查 `cubelet.index_format`。从原访问方法迁移时需要新建索引。
