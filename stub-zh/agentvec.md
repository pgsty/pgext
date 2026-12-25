## 用法

来源：

- [README.md](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/README.md)
- [agentvec.control](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/agentvec/agentvec.control)
- [lib.rs](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/agentvec/src/lib.rs)
- [agentvec.md](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/docs/agentvec.md)
- [Cargo.toml](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/agentvec/Cargo.toml)

`agentvec` 为频繁写入的向量集合提供近似近邻索引。新向量在合并到压缩段之前即可检索。请安装 pgvector 以及与 PostgreSQL 14–18 对应的扩展库，在测试库中以超级用户创建两个扩展。

```sql
CREATE EXTENSION vector;
CREATE EXTENSION agentvec;
CREATE TABLE items (id bigint PRIMARY KEY, embedding vector(768));
CREATE INDEX items_vec_idx ON items USING agentvec (embedding vector_l2_ops);
INSERT INTO items VALUES (1, array_fill(1::real, ARRAY[768])::vector);
SELECT id FROM items ORDER BY embedding <-> array_fill(1::real, ARRAY[768])::vector LIMIT 10;
```

示例使用 L2 距离。用精确扫描测量召回率，并在有代表性的数据上查看查询计划。小表可能使用顺序扫描。普通持久表无需预加载。为支持 `UNLOGGED` 表上索引的恢复，上游要求将 `agentvec-0.1.0` 加入 `shared_preload_libraries` 并重启。Neon 版本使用独立的 ABI，这一恢复路径还需要 `neon_rmgr`。
