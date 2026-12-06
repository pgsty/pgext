## 用法

来源：

- [pg_lamina.control](https://github.com/justusepostgres/pg_lamina/blob/v0.3.1/pg_lamina.control)
- [pg_lamina--0.3.0--0.3.1.sql](https://github.com/justusepostgres/pg_lamina/blob/v0.3.1/sql/pg_lamina--0.3.0--0.3.1.sql)
- [README.md](https://github.com/justusepostgres/pg_lamina/blob/v0.3.1/README.md)

- [README.md](https://github.com/justusepostgres/pg_lamina/blob/080005d7171bf22945f46cbe39250c901900c954/README.md)
- [pg_lamina.control](https://github.com/justusepostgres/pg_lamina/blob/080005d7171bf22945f46cbe39250c901900c954/pg_lamina.control)
- [Cargo.toml](https://github.com/justusepostgres/pg_lamina/blob/080005d7171bf22945f46cbe39250c901900c954/Cargo.toml)
- [LICENSE](https://github.com/justusepostgres/pg_lamina/blob/080005d7171bf22945f46cbe39250c901900c954/LICENSE)

`pg_lamina` 0.3.0 将事务性 Parquet 段存入 PostgreSQL 表，并通过 DataFusion 执行分析查询，支持 PostgreSQL17–19。转换现在会保留原堆表并安装插入采集触发器，但不会将 UPDATE 或 DELETE 同步到分析副本。

### 转换与查询

由超级用户安装扩展，并使用当前的 lamina 模式：

```sql
CREATE EXTENSION pg_lamina;
CREATE TABLE public.lamina_source (region text, amount double precision);
INSERT INTO public.lamina_source VALUES ('west', 125), ('west', 200);
BEGIN;
SELECT lamina.convert_table('public.lamina_source', 'events');
SELECT * FROM lamina.query(
  'SELECT region, sum(amount) AS total FROM events GROUP BY region'
);
COMMIT;
```

转换会持有排他锁直到事务结束，只接受普通的持久堆表。提交后保留源表，回滚则撤销转换。分析表是目录条目，不是普通 PostgreSQL 关系；源表的索引、约束、默认值和权限不会转移。

### 采集与维护

```sql
INSERT INTO public.lamina_source VALUES ('east', 80);
SELECT lamina.flush_table('events');
SELECT lamina.compact_table('events');
SELECT name, row_count FROM lamina.tables;
SELECT lamina.profile_query('SELECT count(*) FROM events');
```

语句级触发器将 INSERT/COPY 行缓冲到持久 delta 表，`lamina.query` 可立即查询这些行。`lamina.ingest_batch_rows` 控制刷新：0 表示每条语句都刷新，-1 表示等待显式刷新。`lamina.append_table` 接收模式匹配的批次表，以及明确的 drop/truncate/keep 清理策略。`lamina.attach_staging_table` 和 `lamina.detach_staging_table` 管理采集触发器。压实会重写数据段与摘要。

### 边界与升级

`lamina.query` 使用 DataFusion 语义，只允许读操作，需要超级用户，单次最多返回 10,000 行。支持布尔、整数、双精度、文本及有限日期和无时区时间戳；不支持 numeric、timestamptz、数组和域。不支持分区、继承、临时或不记日志的源表。

`lamina.memory_limit_mb` 限制受跟踪的查询内存；`lamina.query_workers` 与每后端缓存仍需单独规划。本版本的数据段与 delta 行存于 WAL 保护的表，可通过 PostgreSQL 备份和物理复制保护；恢复目标需要匹配的扩展二进制。安装新库与 SQL 文件，按上游流程重启后执行：

```sql
ALTER EXTENSION pg_lamina UPDATE TO '0.3.0';
```

升级会保留现有数据段。旧 pg_analytics/analytics 预发布镜像具有独立的兼容性边界，不能与正式版本化的 pg_lamina 安装混用。

### 0.3.1 版本

0.3.1 保留上述 PostgreSQL 17–19 接口与存储边界。提供的 0.3.0 到 0.3.1 脚本仅转换版本，不修改 SQL 对象。安装匹配的库和升级文件并按上游流程重启后，执行 `ALTER EXTENSION pg_lamina UPDATE TO '0.3.1'`。更早的安装必须具备完整受支持升级链；旧 README 示例只升级到 0.3.0。
