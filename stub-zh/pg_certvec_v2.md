## 用法

来源：

- [README.md](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/README.md)
- [src_v4/pg_certvec_v2.control](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/src_v4/pg_certvec_v2.control)
- [src_v4/pg_certvec--1.0.sql](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/src_v4/pg_certvec--1.0.sql)
- [src_v4/pg_certvec_v2.c](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/src_v4/pg_certvec_v2.c)
- [src_v4/Makefile](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/src_v4/Makefile)
- [scripts_s45/bench_pg17_s45_complete.py](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/scripts_s45/bench_pg17_s45_complete.py)
- [LICENSE](https://github.com/lqs-homepage/PM-MaxSim/blob/dd99cc1a553c8838b41cc62f0aa1c80367db6f6e/LICENSE)

`pg_certvec_v2` 1.0 是 PM-MaxSim 中面向 PostgreSQL 17 的实验性 CertVec 集成，将谓词过滤向量检索、SQL 聚合和 `CustomScan` 路径连接到外部 C++20 索引引擎。所审阅产物针对 PostgreSQL 17.12；基准结果不能视为兼容性或生产可用性保证。

### 启用已审阅的 SQL 接口

上游安装测试脚本明确将 `src_v4/pg_certvec--1.0.sql` 安装为 `pg_certvec_v2--1.0.sql`，并配套安装控制文件与库。这个文件名映射不可省略：仓库还保留了导出符号不同的旧 `pg_certvec` 控制文件和库，不能将旧库与 v2 SQL 混用。

安装匹配的 PostgreSQL 模块，并确保服务器可以加载 `libpm_certvec` 及其依赖。加入模块时保留现有预加载项，重启 PostgreSQL 后由超级用户启用。

```ini
shared_preload_libraries = 'pg_certvec_v2'
```

```sql
CREATE EXTENSION pg_certvec_v2;
SELECT extversion FROM pg_extension WHERE extname = 'pg_certvec_v2';
```

原生引擎依赖 CRoaring 和 C++20；可选的 Linux 加速与 I/O 库不属于 PostgreSQL 扩展依赖。所附基准脚本包含特定机器的工作目录与资源参数，不能直接作为通用部署脚本。

### 查询已有索引

先准备兼容的外部 CertVec 索引、对应的整数 `doc_id` 关系以及维度和布局正确的 float32 查询向量字节。在这个 psql 示例中，`query_hex` 包含查询向量的十六进制字节；PostgreSQL 操作系统账户需要能够读取索引目录。

```sql
SELECT *
FROM pm_certvec_topk(
    '/data/docs768', '',
    (SELECT pm_roaring_agg(doc_id) FROM docs WHERE nc5 = true),
    decode(:'query_hex', 'hex'),
    1, 10, 0.05, 128, 3000
);
```

`pm_roaring_agg(int4)` 构造序列化候选过滤器，`pm_aux_agg(int4, float4)` 构造辅助分数。`pm_certvec_topk`、`pm_certvec_thresh` 和 `pm_certvec_hybrid_topk` 返回文档 ID 与分数。`certvec_score` 和 `certvec_hybrid_score` 支持声明式查询；应通过 `EXPLAIN` 检查是否出现 `CertVecScan`，不能假定所有 SQL 形态都会重写。

### 索引、缓存与安全边界

`pm_certvec_info`、`pm_certvec_cache_stats` 和 `pm_certvec_reset_cache_stats` 用于检查外部索引及缓存。v2 仍使用 `pg_certvec.*` 参数前缀，包括 `pg_certvec.cache_mb`、`pg_certvec.tier_mode`、`pg_certvec.use_o_direct` 和 `pg_certvec.enable_custom_scan`。共享缓存大小需在服务器启动前配置。

它不是 PostgreSQL 的 `CREATE INDEX` 访问方法。索引生成、外部文件生命周期以及与表行的对应关系需要遵循上游产物流程；不能假定普通表写入会维护这些文件。备份应同时覆盖表数据及匹配索引产物。所审阅实现中，每个后端最多缓存八组已打开的索引与 sidecar。

仅向可信调用方开放，并传入格式正确的二进制数据：SQL 接口涉及服务器文件路径及原生字节解析。所审阅文件集未提供扩展升级脚本，也没有其他 PostgreSQL 主版本的兼容性证据。
