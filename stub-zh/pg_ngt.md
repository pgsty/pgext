## 用法

来源：

- [README.md](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/README.md)
- [pg_ngt.control](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/pg_ngt.control)
- [LICENSE](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/LICENSE)
- [sql/pg_ngt--0.1.0.sql](https://github.com/masajiro/pg-ngt/blob/256a9d609e7811355036aa2d9d09da122619a7fc/sql/pg_ngt--0.1.0.sql)

`pg_ngt` 0.1.0 在 PostgreSQL 18 上为 `vector` 类型添加 NGT 索引。它仍处于实验阶段，尚无完整的崩溃恢复、复制或备份保证。

### 启用与检索

由管理员安装原生库及依赖扩展，无需预加载。

```sql
CREATE EXTENSION vector;
CREATE EXTENSION pg_ngt;
CREATE TABLE ngt_items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO ngt_items VALUES (1, '[1,2,3]'), (2, '[1,2,4]');
CREATE INDEX ON ngt_items USING ngt (embedding vector_l2_ops);
SELECT id FROM ngt_items ORDER BY embedding <-> '[1,2,3]' LIMIT 2;
```

`vector_l2_ops` 对应 `<->`，`vector_cosine_ops` 对应 `<=>`，`vector_l1_ops` 对应 `<+>`。索引支持 1–2,000 维。候选上限和过滤条件可能使结果少于请求数量；零范数向量不适合余弦检索。

### 配置与维护

`ngt.search_candidates`、`ngt.epsilon` 和 `ngt.max_candidates` 控制检索；`ngt.cache_entries` 限制缓存图数量，但图内存由各连接独立占用，不受 `work_mem` 限制。

`ngt_publish_snapshot(regclass)` 允许获授权的索引所有者保存图供后续会话使用。`ngt_cache_stats()` 默认限制访问，`ngt_clear_cache()` 清理当前会话缓存。仅支持持久堆表，不支持并发或并行构建、备库扫描、临时表或不写日志的表。VACUUM 不回收索引空间，应使用 REINDEX。
