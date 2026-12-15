## 用法

来源：

- [Release 3.7.4](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.4)
- [Release 3.7.2](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.2)
- [Release 3.7.3](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.3)
- [Control 3.7.3](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.3/pg_lake/pg_lake.control)

- [3.7.0 pg_lake.control](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.0/pg_lake/pg_lake.control)
- [3.7.0 v3.7.0](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.0)
- [3.7.0 table-options.md](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.0/docs/table-options.md)
- [3.7.0 data-types.md](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.0/docs/data-types.md)
- [3.7.0 iceberg-catalogs.md](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.0/docs/iceberg-catalogs.md)

- [Upstream source](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.6.2)

- [当前上游](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.6.1)
- [当前上游](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.1/docs/table-options.md)
- [当前上游](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.1/docs/iceberg-catalogs.md)

- [官方 pg_lake README](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/README.md)
- [版本 3.6 控制文件](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_lake/pg_lake.control)
- [官方构建和启动指南](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/docs/building-from-source.md)
- [官方项目文档索引](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/docs/README.md)
- [pg_lake v3.5.3 发布说明](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.5.3)
- [DuckDB Secret 管理器](https://duckdb.org/docs/stable/configuration/secrets_manager.html)
- [上游 v3.5.10 发布说明](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.5.10)

- [Upstream 3.6.0](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.6.0)
- [3.5 to 3.6 SQL](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_lake/pg_lake--3.5--3.6.sql)
- [Release 3.7.5](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.5)
- [Control 3.7.5](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.5/pg_lake/pg_lake.control)

`pg_lake` 是 Snowflake PostgreSQL 湖仓套件的顶层扩展。它会安装查询对象存储文件和创建事务型 Iceberg 表所需的表访问、Iceberg、COPY、查询引擎、扩展基础设施和映射组件。PostgreSQL 扩展负责查询规划与事务协调，独立的本地 `pgduck_server` 进程则使用 DuckDB 执行向量化计算。

3.7.5 软件包支持 PostgreSQL 16–19，八个随包扩展的 SQL 版本均为 `3.7`。扩展库和查询服务器须使用同一发行版本。

### 启动打包版服务栈

PIGSTY 的 RPM 和 DEB 将 `pgduck_server` 安装在相应 PostgreSQL 主版本的 bin 目录中。启动并监管该进程后再创建扩展。

将 `pg_extension_base` 加入 `shared_preload_libraries`，然后重启 PostgreSQL：

```ini
shared_preload_libraries = 'pg_extension_base'
```

`pgduck_server` 默认监听 `/tmp/.s.PGSQL.5332`，socket 权限为 `0770`。应使用 PostgreSQL 的操作系统用户启动它，确保 PostgreSQL 可以访问该 socket；不要直接使用无关的登录用户运行裸命令。

```bash
# PostgreSQL 18 example. Substitute the installed major (16-19).
PG_LAKE_SERVER=/usr/lib/postgresql/18/bin/pgduck_server
# RHEL-compatible systems use /usr/pgsql-18/bin/pgduck_server.

sudo install -d -o postgres -g postgres -m 0700 \
  /var/lib/pg_lake /var/lib/pg_lake/extensions
sudo install -d -o postgres -g postgres -m 0750 /var/cache/pg_lake
sudo -u postgres -H "$PG_LAKE_SERVER" \
  --pidfile /var/lib/pg_lake/pgduck_server.pid \
  --duckdb_database_file_path /var/lib/pg_lake/pgduck_server.db \
  --extensions_dir /var/lib/pg_lake/extensions \
  --cache_dir /var/cache/pg_lake
```

该命令会以前台方式持续运行，不能退出；生产环境应交由服务管理器监管。如果使用独立服务账号，应将其加入 `postgres` 用户组，并使用 `--unix_socket_group postgres --unix_socket_permissions 0770` 启动服务。

在另一个终端中先验证查询引擎，再创建扩展：

```bash
sudo -u postgres psql -X \
  "host=/tmp port=5332 dbname=postgres connect_timeout=2" \
  -c 'SELECT version();'
```

然后在目标数据库中创建完整的依赖树：

```sql
CREATE EXTENSION pg_lake CASCADE;
SELECT lake.version();
```

### 配置对象存储访问

对象存储凭据由 `pgduck_server` 解析，而不是由 PostgreSQL 后端解析。AWS 与 GCP 可以使用各自的标准凭据链。对于 MinIO 等本地 S3 兼容服务，先创建存储桶，再直接连接 `pgduck_server` 创建持久化的 DuckDB Secret：

```bash
sudo -u postgres psql -X -h /tmp -p 5332 -d postgres
```

```sql
CREATE PERSISTENT SECRET pglake_object_store (
    TYPE S3,
    KEY_ID 'access-key',
    SECRET 'secret-key',
    REGION 'us-east-1',
    ENDPOINT 'minio.example.com:9000',
    SCOPE 's3://analytics-bucket',
    URL_STYLE 'path',
    USE_SSL false
);
```

连接 PostgreSQL，并在创建表的同一会话中指定托管 Iceberg 数据的位置：

```sql
SET pg_lake_iceberg.default_location_prefix =
    's3://analytics-bucket/warehouse';
```

### 核心工作流

创建和修改事务型 Iceberg 表：

```sql
CREATE TABLE measurements (
    station_name text NOT NULL,
    measured_at timestamptz NOT NULL,
    value double precision
) USING iceberg;

INSERT INTO measurements VALUES
    ('Istanbul', now(), 18.5),
    ('Haarlem', now(), 9.3);
```

通过 `COPY` 导入或导出 Parquet、CSV 或换行符分隔的 JSON 文件：

```sql
COPY (SELECT * FROM measurements)
TO 's3://analytics-bucket/export/measurements.parquet';

COPY measurements
FROM 's3://analytics-bucket/import/measurements.parquet';
```

直接查询文件，无需先将其载入 PostgreSQL：

```sql
CREATE FOREIGN TABLE external_events ()
SERVER pg_lake
OPTIONS (path 's3://analytics-bucket/events/*.parquet');

SELECT count(*) FROM external_events;
```

### 组件索引

- `pg_lake`：元扩展，并提供 `lake.version()`。
- `pg_lake_table`：数据湖 FDW、Iceberg 表语法、文件工具和表目录。
- `pg_lake_iceberg`：Iceberg 元数据、快照、清单和目录集成。
- `pg_lake_copy`：拦截针对对象存储文件和湖格式的 `COPY`。
- `pg_lake_engine`：共享查询重写、类型转换、清理以及 `pgduck_server` 客户端层。
- `pg_extension_base`：预加载和生命周期工作进程基础设施。
- `pg_extension_updater`：可选的启动工作进程，用于更新已安装的扩展。
- `pg_map`：为嵌套湖数据生成 PostgreSQL 映射类型。

### 运营注意事项

- 每台可能执行湖查询的 PostgreSQL 主机都必须运行 `pgduck_server`。应使用服务管理器监管进程，并在承载流量前验证本地 socket。
- 默认 socket 权限为 `0770`，其属主和属组取决于启动 `pgduck_server` 的账号。服务用户不匹配时会出现 `ERROR: could not start query engine`。
- S3 及兼容存储的凭据由 DuckDB Secret/凭据链解析。仅授予工作负载所需的存储桶权限。
- 首次启动可能下载 DuckDB Spatial 扩展。请确保服务账号具备必要的网络权限，并能写入状态目录和缓存目录。
- `CREATE PERSISTENT SECRET` 创建的凭据可跨服务重启保留，但 DuckDB 会将其以未加密形式存放在 `~/.duckdb/stored_secrets`。应保持服务账号及其主目录不变，限制文件权限，并按凭据进行保护。
- 默认内存上限为系统内存的 80%。当 PostgreSQL 与 `pgduck_server` 共用生产主机时，应显式设置 `--memory_limit`。
- Iceberg 写入会按语句创建 Parquet 文件。应批量插入并定期运行 `VACUUM`，避免产生大量小文件。
- PostgreSQL 扩展、`pgduck_server`、对象存储数据和 Iceberg 目录共同构成一个部署单元。单独创建扩展并不能证明外部服务可用；备份和升级时也应分别核验这些组件。

### 升级服务栈

把库和 `pgduck_server` 一并升至 3.7.5，重启加载旧库的进程。已有 3.7.4 安装保留 SQL 版本 3.7。从更早的 SQL 版本升级时，按依赖顺序将已安装的组件更新到 3.7，再在各库核对版本。

```sql
ALTER EXTENSION pg_lake UPDATE TO '3.7';
SELECT extname, extversion
FROM pg_extension
WHERE extname LIKE 'pg_lake%'
   OR extname IN ('pg_extension_base', 'pg_extension_updater', 'pg_map')
ORDER BY extname;
```

`3.5.3` 补丁加强了对象删除时的凭据选择，并避免发布无表名的目录条目。它仍使用 SQL 版本 `3.5`，因此仅凭 SQL 版本不能证明补丁级二进制已部署到位。

### 上游 3.5.10 变化

3.5.10 加强了对目录返回的凭据端点与文件路径的限制，固定后台工作进程的搜索路径，并增加 Iceberg 元数据校验。它支持目录下发的 Azure SAS 令牌，以及通过 `pg_lake_iceberg.horizon_tls_ca_path` 设置自定义 Horizon TLS CA 路径。查询服务器也将无效嵌套值和过大结果处理为错误，避免崩溃。升级时应部署互相匹配的扩展动态库和查询服务器二进制。

### 3.5.10 变化

上游 3.5.10 在目录停止下发凭据后清理缓存的临时凭据，保留对象存储中的 Iceberg 目录 URL，并将 Brotli 更新到 1.1.1 以修复 CVE-2026-111497。部署时应匹配扩展动态库和 `pgduck_server`，SQL 版本仍为 3.5。

### 上游 3.6.0

上游 3.6.0 增加 PostgreSQL 19 支持，并使用 DuckDB 1.5.6。应部署匹配动态库与 `pgduck_server`，保持预加载 `pg_extension_base`，重启加载旧库的进程，并执行所提供的 SQL 升级到 3.6。此组件从 3.5 到 3.6 的 SQL 迁移为空，但运行库及依赖仍须按同一发布协调升级。

### 上游 3.6.1 目录行为

通过 `catalog = 'snowflake'` 挂接且自动推断列的只读表，现在默认将 `lowercase_column_names` 设为 true。其他文档描述的只读目录场景保留原有默认值；该选项在建表时固定，不会重命名已有列。挂接新表时应检查推断列名与大小写冲突。

整个家族的 SQL 版本仍为 3.6。扩展库与 `pgduck_server` 需要匹配部署，该补丁也在查询服务中包含 Brotli 解码器安全修正。既有软件包版本单独记录，不能证明已安装这一上游补丁。

### 上游 3.6.2

3.6.2 补丁修正 pgduck_server 逐字节传输 CSV 值的处理。应部署与扩展库匹配的查询服务二进制，并重新连接或重启仍持有旧代码的进程。组件 SQL 版本仍为 3.6，extversion 不变不能证明查询服务修复已经安装。软件包可用性仍是单独的目录事实。

### 上游 3.7.0

3.7.0 发行版将本组件的控制版本更新为 3.7。前面的旧版本章节描述历史行为和软件包示例。应使用匹配的库与 `pgduck_server` 协同升级整个扩展族，重启持有旧代码的进程，并执行提供的扩展升级脚本，将 SQL 版本更新至 3.7。这不代表相应软件包已经可用。

新挂接的只读 `catalog = 'snowflake'` 表默认启用 `lowercase_column_names`，该选项在建表时固定，大小写折叠冲突会报错。对于 PostgreSQL 17+ 的无限间隔，`out_of_range_values = 'error'` 会拒绝写入，`clamp` 则静默保存为 NULL。启用前应评估这种信息丢失。

### 上游 3.7.2 与 3.7.3

3.7.2 修复了 PostgreSQL 18.7 导致的 Iceberg UPDATE/DELETE 故障，纠正 DELETE RETURNING 元组处理，并回移了读取和裁剪修复。3.7.3 修复以 NULL 字段 ID 匹配嵌套字段的问题，并在 DELETE 时释放逐行的值数组与空值数组。应部署相互匹配的扩展库和 `pgduck_server`；这些补丁保留 SQL 版本 3.7，因此仅凭 `extversion` 无法确定是否已安装修复。

### 上游 3.7.4

3.7.4 拒绝 COPY TO 查询中嵌套的 `SELECT INTO`。各家族扩展仍使用自身的 SQL 版本，本次十个组件的 control 均为 3.7；应部署匹配的库与查询服务器，而不是请求不存在的 SQL 版本 3.7.4。

### 上游 3.7.5

3.7.5 在推断外表列之前检查权限，限制数据文件合并时的内存用量，并允许后续合并在某轮失败后继续运行。SQL 版本仍为 `3.7`。请一并更新 `pgduck_server` 和所有已安装组件，包括可选的 `pg_lake_spatial` 子包。
