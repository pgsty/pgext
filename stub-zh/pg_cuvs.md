## 用法

来源：

- [README.md](https://github.com/pg-cuvs/pg_cuvs/blob/20a80ed1ad7f18653fd35b912f233e85555e28d3/README.md)
- [pg_cuvs.control](https://github.com/pg-cuvs/pg_cuvs/blob/20a80ed1ad7f18653fd35b912f233e85555e28d3/pg_cuvs.control)
- [pg_cuvs--0.9.4--0.9.5.sql](https://github.com/pg-cuvs/pg_cuvs/blob/20a80ed1ad7f18653fd35b912f233e85555e28d3/sql/pg_cuvs--0.9.4--0.9.5.sql)
- [v0.9.5 release](https://github.com/pg-cuvs/pg_cuvs/releases/tag/v0.9.5)
- [README.md](https://github.com/pg-cuvs/pg_cuvs/blob/b5244bfac791ada4e94cf9bc9e83ac8450d59ae7/README.md)
- [pg_cuvs.control](https://github.com/pg-cuvs/pg_cuvs/blob/b5244bfac791ada4e94cf9bc9e83ac8450d59ae7/pg_cuvs.control)
- [CHANGELOG.md](https://github.com/pg-cuvs/pg_cuvs/blob/b5244bfac791ada4e94cf9bc9e83ac8450d59ae7/CHANGELOG.md)

`pg_cuvs` 0.9.5 集成 NVIDIA cuVS GPU 向量检索与 GPU 辅助的 pgvector HNSW 构建。文档运行环境为 Linux/PostgreSQL16，需匹配的 GPU 守护进程、CUDA/cuVS 环境及 vector 扩展。应按实际负载验证显存需求与召回率。

### 启用与查询

安装匹配的模块和守护进程，将 pg_cuvs 追加到预加载列表并重启 PostgreSQL。创建扩展后，可为现有向量列建立索引：

```sql
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION pg_cuvs;
CREATE TABLE cuvs_items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO cuvs_items VALUES (1, '[1,0,0]'), (2, '[0,1,0]');
CREATE INDEX cuvs_items_idx ON cuvs_items USING cagra (embedding vector_l2_ops);
EXPLAIN SELECT id FROM cuvs_items ORDER BY embedding <-> '[1,0,0]' LIMIT 2;
```

cagra 与 ivfpq 为近似方法，flat 执行穷举 GPU 检索。pg_cuvs_hnsw 在 GPU 上构建并在 CPU 上查询 pgvector HNSW 页。`cuvs.k` 控制候选数，与 SQL LIMIT 独立。`pg_stat_gpu_search` 和索引身份辅助函数用于诊断；EXPLAIN 能确认所选执行路径，不能证明召回率。

### 存储与写入边界

新的单 GPU CAGRA 索引默认使用 PostgreSQL 页存储与 WAL。旧格式索引在重建前仍保留原有旁路文件。仅支持旧格式的 CUVS_PAGE_FORMAT=0 构建可创建分片索引，但不能打开页格式索引；只降级二进制不会转换存储格式。

分片 CAGRA 与 IVF-PQ 以 SQLSTATE0A000 拒绝 INSERT、COPY 及新增索引条目的更新。应先加载数据，或重建为支持持续写入的单 GPU CAGRA 索引。旧格式旁路文件与日志需要独立备份恢复，不能套用页格式的 WAL 保证。依赖旧索引图之前，应检查发布说明中的自定义索引目录和旧压实问题。

### 升级、权限与错误

```sql
ALTER EXTENSION pg_cuvs UPDATE TO '0.9.4';
```

应用 SQL 升级前，安装匹配的两端二进制，并重启 PostgreSQL 与守护进程。创建页格式索引前应规划存储降级方案，并保留能读取页格式的二进制用于恢复。此版本为批量和过滤检索加入行级安全检查，按权限过滤统计信息，并要求索引所有者或超级用户才能重置熔断状态。

规划之后守护进程失败会报错，不会将执行中的语句静默切换到 CPU。应回滚并检查重试计划。`enable_cuvs=off` 关闭 GPU 规划。显存分配及 SDK、设备行为依赖具体环境，单个 GPU 上的成功测试不能证明普遍兼容。

### 升级至 0.9.5

安装匹配的守护进程与扩展二进制，重启守护进程和 PostgreSQL 后执行 `ALTER EXTENSION pg_cuvs UPDATE TO '0.9.5'`。此补丁无需对已有索引执行 `REINDEX`。新版本加入 `pg_cuvs_build_ivfflat`，用于 GPU 训练的 IVF-Flat 构建。
