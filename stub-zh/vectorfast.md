## 用法

来源：

- [README.md](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/CHANGELOG.md)
- [vectorfast.control](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/vectorfast.control)
- [sql/vectorfast--0.3.0.sql](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/sql/vectorfast--0.3.0.sql)

`vectorfast` 0.3.0 一并启用随包提供的 `vector` 扩展与 `calico` 缓冲区管理器。这项实验性变更影响整个集群，应先在独立集群验证相同的服务端构建和恢复步骤。

### 启用

要求 Linux x86-64、PostgreSQL 18 或 19、匹配的非 LTO 服务端或调试符号，以及运行时 Capstone。保留其他预加载项并重启服务。

```ini
shared_preload_libraries = 'vectorfast'
```

```sql
CREATE EXTENSION vectorfast;
SELECT calico.status();
SELECT * FROM calico.pool;
```

以超级用户身份在显式事务块之外创建扩展：vectorfast 依赖 vector 和 calico，并激活 Calico。激活影响普通关系及所有数据库。后续服务重启后，需要再次在事务块之外调用 calico.activate()；已有 SQL 对象不会自动重新激活。

```sql
CALL calico.activate();
```

### 0.3.0 中的 MorphCache

`calico.optimistic_reads` 和 `hnsw.enable_prefetch` 默认开启。对于至少 256 维的 HNSW 查询，`hnsw.enable_morphcache` 默认启用共享内存缓存，复用向量和图邻居，无需重建索引。`hnsw.morph_cache_size` 是启动参数，默认值 `-1` 按 `shared_buffers` 的约 20% 分配预算，设为 `0` 可禁用。调整预算后需重启并重新激活缓冲池。
