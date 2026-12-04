## 用法

来源：

- [modules/vexec_parquet/README.md](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/README.md)
- [modules/vexec_parquet/vexec_parquet.control](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/vexec_parquet.control)
- [modules/vexec_parquet/vexec_parquet--1.0.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/vexec_parquet--1.0.sql)
- [modules/vexec_parquet/vexec_parquet--1.0--1.1.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/vexec_parquet--1.0--1.1.sql)
- [modules/vexec_parquet/Makefile](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/Makefile)

`vexec_parquet` 1.1 包含于 pg_vexec0.0.7，是使用 Apache Arrow C++26 读写本地或 S3 Parquet 的 PostgreSQL19 表访问方法。Parquet 文件不受 PostgreSQL WAL 保护，这是使用时必须考虑的恢复限制。

### 创建表

预加载此库后重启；使用 vexec 批处理执行器时也需预加载 vexec。由超级用户创建不可迁移的 SQL 扩展：

```ini
shared_preload_libraries = 'vexec,vexec_parquet'
```

```sql
CREATE EXTENSION vexec_parquet;
CREATE TABLE parquet_events (id bigint, kind text)
  USING vexec_parquet WITH (codec = 'zstd', row_group_rows = 131072);
INSERT INTO parquet_events VALUES (1, 'created');
SELECT * FROM parquet_events;
SELECT * FROM vexec_parquet.files('parquet_events'::regclass);
```

没有 location 选项的表拥有可写文件。`location` 选项则将现有文件暴露为只读表，声明列应与文件模式匹配。`vexec_parquet.columns()` 和 `vexec_parquet.column_list()` 可检查文件模式。`storage` 指定自有文件根目录，`codec` 与 `row_group_rows` 控制新文件布局。

### 权限与恢复

外部文件位置需要 pg_read_server_files 权限，自定义存储根目录需要 pg_write_server_files 权限。敏感文件辅助函数撤销了 PUBLIC 执行权限。S3 凭据应通过管理员参数或 SDK 凭据链提供，URI 内的凭据会被拒绝。可选的 vexec 集成不属于 control 文件依赖。

自有文件中的行通过 MVCC 目录跟踪，但文件本身不会通过备库复制、逻辑解码、基础备份之后的 PITR 或 pg_upgrade 恢复。迁移应采用文档规定的转储恢复方式，并独立保存外部数据。恢复目标需要匹配的二进制与存储访问权限。

文件内部的已删除行不会自动压实。VACUUM 回收符合条件的元数据或文件，VACUUM FULL 或 CLUSTER 会重写表。不支持并发创建或重建索引。外部文件表拒绝写入、索引和分区，应使用查询形式的 COPY 导出。PostgreSQL 的关系大小函数不能衡量外部 Parquet 字节数。
