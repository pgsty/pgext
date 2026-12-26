## 用法

来源：

- [README.md](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/CHANGELOG.md)
- [calico.control](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/calico.control)
- [sql/calico--0.2.sql](https://api.pgxn.org/src/pgvectorfast/pgvectorfast-0.3.0/sql/calico--0.2.sql)

`calico` 替换整个集群的共享缓冲区管理器，影响每个数据库的普通关系。发行包 0.3.0 中 `calico` 的 SQL 扩展版本仍为 0.2。部署前应在独立集群验证相同的服务端构建及恢复步骤。

### 启用与检查

使用 Linux x86-64 与 PostgreSQL 18 或 19，并提供匹配的非 LTO 服务端符号或调试符号。运行时必须保留 Capstone。将库加入现有预加载列表并重启，然后以超级用户执行以下操作。激活调用必须位于事务块之外。

```ini
shared_preload_libraries = 'vectorfast'
```

```sql
CREATE EXTENSION calico;
SELECT calico.status();
CALL calico.activate();
SELECT * FROM calico.pool;
```

### 激活与监控

`calico.status()` 返回当前模式。超级用户在事务块外调用 `calico.activate(timeout_ms)`，默认超时为 30000 毫秒，公共执行权限已撤销。激活状态持续到下一次服务端重启，重启后需要再次激活。用 `calico.pool_statistics()` 或 `calico.pool` 查看映射和统计。

发行包提供兼容的 `vector` 扩展。单独安装 `calico` 时可省略它，组合扩展 `vectorfast` 则依赖两者。

### 0.3.0 中的 MorphCache

`calico.optimistic_reads` 和 `hnsw.enable_prefetch` 默认开启。对于至少 256 维的 HNSW 查询，`hnsw.enable_morphcache` 默认启用共享内存缓存，复用向量和图邻居，无需重建索引。`hnsw.morph_cache_size` 是启动参数，默认值 `-1` 按 `shared_buffers` 的约 20% 分配预算，设为 `0` 可禁用。调整预算后需重启并重新激活缓冲池。
