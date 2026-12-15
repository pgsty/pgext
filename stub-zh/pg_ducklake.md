## 用法

来源：

- [README](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/README.md)
- [Release 1.1.0](https://github.com/relytcloud/pg_ducklake/releases/tag/v1.1.0)
- [Documentation](https://github.com/relytcloud/pg_ducklake/tree/v1.1.0/pg_ducklake/docs)
- [pg_ducklake.control](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/pg_ducklake/pg_ducklake.control)
- [pg_ducklake--1.0.3--1.1.0.sql](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/pg_ducklake/sql/pg_ducklake--1.0.3--1.1.0.sql)
- [settings.md](https://github.com/relytcloud/pg_ducklake/blob/v1.1.0/pg_ducklake/docs/settings.md)

`pg_ducklake` 为 PostgreSQL 增加 DuckLake 表。DuckLake 元数据存储在 PostgreSQL 中，表数据以 Parquet 格式存储并通过 DuckDB 查询，让 PostgreSQL SQL 客户端可以使用快照、时间旅行查询、分区、排序键和外部对象存储等湖仓功能。

1.1.0 新增 PostgreSQL 19 支持，PGSTY 包覆盖 PostgreSQL 15–19。将 `pg_ducklake` 加入 `shared_preload_libraries`，重启 PostgreSQL 后再创建扩展。

在 PostgreSQL 19 上同时预加载 `pg_duckdb` 1.2.3 和 `pg_ducklake` 1.1.0 时，PGSTY 测试中出现过间歇性的目录初始化失败。建议分实例运行。必须共用实例时，请先验证 `ducklake.threads = 1`。本批 40 次单线程测试均通过。

### 创建 DuckLake 表

```sql
CREATE EXTENSION pg_ducklake;

CREATE TABLE events (
  id int,
  kind text,
  ts timestamptz
) USING ducklake;

INSERT INTO events VALUES
  (1, 'login', now()),
  (2, 'click', now());

SELECT * FROM events ORDER BY id;
```

当数据需要放在默认路径之外时，应显式设置表路径：

```sql
CREATE TABLE lake_events (
  id int,
  payload jsonb
) USING ducklake WITH (
  ducklake.table_path = 's3://my-bucket/prefix/'
);
```

### 时间旅行查询

在开启自动提交的 `psql` 中，先记下快照，再删除一行并读取旧值。按上例插入的两行数据，历史快照中的行数为 2，ID 之和为 3。

```sql
SELECT max(snapshot_id) AS before_delete
FROM ducklake.ducklake_snapshot \gset

DELETE FROM events WHERE id = 1;

SELECT count(*), sum(r['id']::integer)
FROM ducklake.time_travel('events', :before_delete::bigint) AS r;
```

### 转换与加载数据

可以从已有的 PostgreSQL 堆表或外部数据读取器创建 DuckLake 表：

```sql
CREATE TABLE row_store AS
SELECT i AS id, 'hello pg_ducklake' AS msg
FROM generate_series(1, 10000) AS i;

CREATE TABLE col_store USING ducklake AS
SELECT * FROM row_store;

CREATE TABLE titanic USING ducklake AS
SELECT * FROM ducklake.read_csv('https://raw.githubusercontent.com/datasciencedojo/datasets/master/titanic.csv');
```

### 内联、分区与维护

小批量写入默认内联到元数据中，避免产生大量小 Parquet 文件。可以调整行数限制或显式刷出数据：

```sql
CALL ducklake.set_option('data_inlining_row_limit', 100);
SELECT * FROM ducklake.flush_inlined_data('events'::regclass);
```

为表设置分区键和排序键，以便执行裁剪和分析：

```sql
CALL ducklake.set_partition('events'::regclass, 'bucket(4, id)', 'month(ts)');
CREATE INDEX ON events USING ducklake_sorted (id, ts);
```

当自动后台维护不足时，可以按需执行维护：

```sql
SELECT * FROM ducklake.merge_adjacent_files('events'::regclass);
CALL ducklake.set_option('expire_older_than', '7 days');
SELECT * FROM ducklake.expire_snapshots();
SELECT * FROM ducklake.cleanup_old_files();
```

### 外部 DuckDB 访问

DuckDB 客户端可以挂载同一份 DuckLake 元数据：

```sql
INSTALL ducklake;
LOAD ducklake;
ATTACH 'ducklake:postgres:dbname=postgres host=localhost' AS my_ducklake
  (METADATA_SCHEMA 'ducklake');

SELECT * FROM my_ducklake.public.events;
```

### 注意事项

- 云凭据通过 `ducklake_secret` 外部服务器和逐用户映射存储；应像保护其他数据库密钥一样保护这些目录对象。
- 对于从堆表到 DuckLake 的增量转换，上游指向单独的 `pg_duckpipe` 项目。

### 1.0.3 的正确性与快照修复

1.0.3 修复 auto_explain 导致查询失败、INSERT 执行两次或进程崩溃的问题，并修复非 C 文本排序规则下的过滤、连接及 real 列裁剪。后台维护会将替换后的文件保留到 delete_older_than 允许删除，以保护旧快照读者。直接插入及 COPY FROM STDIN 现在正确保存 numeric、数组值并维护列统计信息。再次运行凭据辅助函数会替换同类型、同范围的 secret，避免旧副本遮蔽新凭据。

### 升级到 1.1.0

更换匹配的二进制文件并重启 PostgreSQL 后，在各个运行 1.0.3 的数据库中执行 `ALTER EXTENSION pg_ducklake UPDATE TO '1.1.0'`，然后核对原有数据和历史快照。升级脚本为使用 `r['id']` 等字段的表达式增加运算符，新版本也支持对 DuckLake 表执行 `TRUNCATE`。
