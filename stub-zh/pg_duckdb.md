## 用法

来源：

- [README.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/README.md)
- [pg_duckdb.control](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/pg_duckdb.control)
- [sql/pg_duckdb--1.2.2--1.2.3.sql](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/sql/pg_duckdb--1.2.2--1.2.3.sql)
- [docs/settings.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/settings.md)
- [docs/foreign_tables.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/foreign_tables.md)
- [docs/transactions.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/transactions.md)
- [docs/gotchas_and_syntax.md](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/docs/gotchas_and_syntax.md)

`pg_duckdb` 1.2.3 内嵌 DuckDB 2.0.1，用于分析 PostgreSQL 表和外部文件。应安装与服务端主版本匹配的文件；上游支持 PostgreSQL 14–19。扩展需要集群预加载，且不可迁移模式。

### 启用与查询

将库加入现有设置并重启 PostgreSQL：

```ini
shared_preload_libraries = 'pg_duckdb'
```

以超级用户安装扩展，并检查具有代表性的查询：

```sql
CREATE EXTENSION pg_duckdb;
CREATE TABLE orders (category text, amount numeric);
INSERT INTO orders VALUES ('a', 10), ('a', 20), ('b', 5);
SET duckdb.force_execution = true;
EXPLAIN SELECT category, sum(amount) FROM orders GROUP BY category;
SELECT category, sum(amount) FROM orders GROUP BY category;
SET duckdb.force_execution = false;
```

DuckDB 专用函数和远程操作可自动选择 DuckDB 执行。`read_parquet`、`read_csv` 与 `read_json` 用于读取外部文件；`duckdb.create_simple_secret` 用于配置存储凭据。

### 1.2.3 的外部表

SQL 升级会创建 `duckdb` 外部服务器，并向 PUBLIC 授予使用权限。只读外部表支持 Parquet、CSV 和 JSON，必须指定位置，可选指定格式与读取选项：

```sql
CREATE FOREIGN TABLE external_orders (
  category text,
  amount double precision
) SERVER duckdb OPTIONS (location 's3://example-bucket/orders.parquet');
SELECT * FROM external_orders;
```

空列列表会请求推断结构，并在创建时访问目标位置；显式声明列则不需要该推断访问。文件访问与凭据按查询角色解析，拥有 SQL 表权限并不代表拥有远程凭据。数据库权限和外部存储权限应分别限制。

### 配置与边界

`duckdb.postgres_role` 控制哪些角色能执行 DuckDB 和管理其凭据；默认仅超级用户允许执行。访问本地文件系统还受到 PostgreSQL 服务端文件角色及 DuckDB 设置的约束。应审慎授予角色成员资格，避免在共享查询历史中暴露凭据。

`duckdb.async_threads` 独立于工作线程控制异步 I/O，默认值为 -1，零会禁用其线程池。`duckdb.ieee_floating_point_ops` 默认为 false。在 PostgreSQL 15 及以上版本中，保留的设置前缀会拒绝未知 DuckDB 参数；过期的启动选项可能导致会话启动失败。

同一事务不能同时写 PostgreSQL 与 DuckDB 表，也不能混合两种引擎的 DDL。应保持 `duckdb.unsafe_allow_mixed_transactions` 关闭，否则可能因部分提交破坏一致性。在 PostgreSQL 函数中执行 DuckDB 仍默认禁用，其不安全模式可能导致崩溃。

### 升级

从 1.2.2 升级前，检查是否已有名为 `duckdb` 的外部服务器。如有重名，请在执行 SQL 升级前解决冲突。1.2.3 将类型 `duckdb.json` 改名为 `duckdb.any_json`，请检查引用旧类型名的 SQL。安装匹配的共享库并重启 PostgreSQL，然后在每个使用该扩展的数据库中执行以下语句。

```sql
ALTER EXTENSION pg_duckdb UPDATE TO '1.2.3';
SELECT extversion FROM pg_extension WHERE extname = 'pg_duckdb';
```
