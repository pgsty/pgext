## 用法

来源：

- [ColdFront v1.0.0 release](https://github.com/pgEdge/coldfront/releases/tag/v1.0.0)
- [Runtime and installation](https://github.com/pgEdge/coldfront/blob/v1.0.0/README.md)
- [Control](https://github.com/pgEdge/coldfront/blob/v1.0.0/extension/coldfront/coldfront.control)
- [SQL definitions](https://github.com/pgEdge/coldfront/blob/v1.0.0/extension/coldfront/coldfront--1.0.sql)
- [Tiered usage](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/usage_tiered.md)
- [Decoupled usage](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/usage_decoupled.md)
- [Application privileges](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/connecting.md)
- [Caveats](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/caveats.md)
- [Column types](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/supported_types.md)
- [Compaction](https://github.com/pgEdge/coldfront/blob/v1.0.0/docs/compaction.md)

`coldfront` 通过同一 SQL 关系提供 PostgreSQL 热分区与可写 Apache Iceberg 数据。v1.0.0 是首个正式生产版本，SQL/control 版本仍为 `1.0`，支持 PostgreSQL 16–18。分层模式归档旧分区，解耦模式将全部行存入 Iceberg；独立分区管理器也能只管理 PostgreSQL 原生分区。

### 启用运行环境

使用该版本配套的依赖：基于 DuckDB 1.5.4 的补丁版 `pg_duckdb` 与补丁版 `duckdb-iceberg`。任意上游 DuckDB 构建并非受支持的组合。配置 PostgreSQL 并重启：

```conf
shared_preload_libraries = 'pg_duckdb,coldfront'
duckdb.allow_unsigned_extensions = true
duckdb.autoinstall_known_extensions = false
duckdb.postgres_role = 'coldfront_duckdb'
coldfront.warehouse = 'wh'
coldfront.lakekeeper_endpoint = 'http://lakekeeper:8181/catalog'
```

允许未签名扩展是为了加载该版本本地构建的 Iceberg 组件；关闭自动安装可避免它被无补丁组件替换。由超级用户在集群中创建一次角色，并在各使用库内创建扩展：

```sql
CREATE ROLE coldfront_duckdb NOLOGIN;
CREATE EXTENSION pg_duckdb;
CREATE EXTENSION coldfront;
```

另外初始化 Lakekeeper 目录、仓库与对象存储，按官方文档配置 S3/Azure 密钥或临时凭据路径；安装扩展不会自动提供凭据。control 固定使用 `coldfront` 模式，不允许重定位。

### 归档分区表

```sql
CREATE TABLE events (
    id bigint GENERATED ALWAYS AS IDENTITY,
    ts timestamptz NOT NULL,
    status text,
    data jsonb,
    PRIMARY KEY (id, ts)
) PARTITION BY RANGE (ts);

CREATE TABLE events_2026_12 PARTITION OF events
    FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
```

通过独立可执行程序登记表，然后安排归档器运行：

```bash
archiver register --table events --period monthly --hot-period "1 month"
archiver
```

分区尚未超过热数据时限时，表仍是普通分区表。首次归档会将堆表改名为 `_events`，安装 `events` 视图，导出冷分区并推进水位。可选保留期限会永久移除过期冷数据，必须长于热数据时限；省略时永久保留冷数据。指向待归档行的强制外键会阻止分区分离，启用分层前应先重新设计这种引用关系。

```sql
SELECT id, ts, status FROM events ORDER BY ts DESC LIMIT 20;
SET coldfront.allow_mixed_writes = off;
UPDATE events SET status = 'reviewed'
WHERE ts >= '2026-12-01' AND id = 42;
```

严格模式拒绝无法明确限定存储层的写入。默认允许跨层写入，但 PostgreSQL 与 Iceberg 之间的提交不具备崩溃原子性。

### 创建纯 Iceberg 表

先在独立事务中创建并提交命名空间，该事务不能包含 PostgreSQL 写入。普通自动提交模式下依次执行：

```sql
SELECT coldfront.create_iceberg_namespace('public');

SELECT coldfront.create_iceberg_table(
    p_schema => 'public',
    p_table => 'events_archive',
    p_columns => '[
      {"name":"id","type":"bigint"},
      {"name":"ts","type":"timestamptz"},
      {"name":"status","type":"text"},
      {"name":"data","type":"jsonb"}
    ]'::jsonb,
    p_partition_cols => '{month(ts)}'
);

INSERT INTO events_archive VALUES (1, now(), 'new', '{"source":"demo"}');
SELECT * FROM events_archive;
```

该调用创建外部 Iceberg 表、PostgreSQL 包装视图与登记记录，DML 实际写入 Iceberg。也可用 `coldfront.adopt_iceberg_table()` 接管已有外部表；接管前必须阅读类型与所有权限制。

### 权限与维护

登记关系后，管理员针对已有应用角色调用 `coldfront.grant_app_access(regrole)`。该函数授予文档规定的 DuckDB 角色、特定函数和配置权限，以及根据登记表确定的访问权限，不授予超级用户或服务端文件访问权限。PUBLIC 无权调用。安装 ColdFront 不会安排 `archiver`、`partitioner` 或 `compactor` 自动运行。

冷数据更新和删除后，运行压缩器重写小文件及位置删除文件。快照过期与孤儿文件删除是需显式启用的破坏性操作；其时间窗口必须长于活跃读取和上传。缩短保留期或删除 Iceberg 数据前，应准备外部目录及对象存储的恢复方案。

### 事务与类型边界

即使在 READ COMMITTED 下，冷层也在整个事务中持有同一 Iceberg 快照；热层遵循 PostgreSQL 隔离语义。两层均能读取本事务自己的写入。混合写入需要 `duckdb.unsafe_allow_mixed_transactions`，某些跨层语句会在事务内启用它。Iceberg PRE_COMMIT 之后、PostgreSQL 提交记录落盘之前发生崩溃，可能只留下已提交的冷层写入；目录提交前上传的文件也可能成为孤儿。

冷层 DML 对 `RETURNING`、语句组合及 DDL 有限制，迁移应用 SQL 前应查阅固定版本的边界说明。支持有界 numeric、JSON、多种一维数组及 pgvector 稠密向量，但不支持任意枚举、复合类型、范围或无界 numeric。`jsonb` 列现在仍返回 `jsonb`；冷层排序及部分比较、分组表达式和计算写入仍与 PostgreSQL 不同或被拒绝。仅在 PostgreSQL 中执行的热层查询保持其原有语义。

### 备份与恢复

扩展配置转储包含关系登记表、水位、分区配置以及向量配置和质心，不包含存储凭据和临时分布式互斥声明。PostgreSQL 转储不会复制 Iceberg 数据或 Lakekeeper 数据库。应协调保留 PostgreSQL、外部目录与对象存储的兼容备份，并在恢复后重新配置凭据。只恢复登记表并不等于恢复冷数据。
