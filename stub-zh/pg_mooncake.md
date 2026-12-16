## 用法

来源：

- [PGSTY 0.3.5 源码包](https://repo.pigsty.io/ext/src/pg_mooncake-0.3.5-source.tar.gz)
- [PGSTY pg_mooncake](https://github.com/pgsty/pg_mooncake)
- [pg_duckdb 1.2.3](https://github.com/duckdb/pg_duckdb/blob/v1.2.3/sql/pg_duckdb--1.2.2--1.2.3.sql)
- [0.3.4 setup and upgrades](https://github.com/pgsty/pg_mooncake/blob/v0.3.4/README.md)
- [0.3.4 SQL procedures](https://github.com/pgsty/pg_mooncake/blob/v0.3.4/src/functions.rs)
- [0.3.4 dependency guard](https://github.com/pgsty/pg_mooncake/blob/v0.3.4/src/sql/bootstrap.sql)
- [0.3.4 release](https://github.com/pgsty/pg_mooncake/releases/tag/v0.3.4)

`pg_mooncake` 通过逻辑复制，在 Arrow 和 Parquet/Iceberg 存储中维护 PostgreSQL 表的只读列存镜像。PGSTY 在 EL9/10、Debian 和 Ubuntu 上提供的 0.3.5 包支持 PostgreSQL 15–19，要求 `pg_duckdb` 1.2.3 或更高版本，并配套使用扫描器 0.0.6。扫描器需要与平台和内嵌的 DuckDB 版本匹配，参考构建使用 DuckDB 2.0.1。0.3.5 源码包仍标注为候选版，上方 GitHub 发布说明对应 0.3.4。

### 配置与启用

管理员应保留已有预加载项，按以下顺序加入两个库并重启 PostgreSQL：

```ini
shared_preload_libraries = 'pg_duckdb,pg_mooncake'
wal_level = logical
duckdb.allow_unsigned_extensions = true
mooncake.extension_repository = '/usr/pgsql-17/share/extension/pg_mooncake'
```

实际路径应取目标服务器的 `pg_config --sharedir` 并追加 `/extension/pg_mooncake`；示例使用 EL 的 PostgreSQL 17 路径。本地 scanner 可在禁用社区扩展时加载。在新会话中以超级用户安装：

```sql
CREATE EXTENSION pg_mooncake CASCADE;
```

安装会检查依赖版本。须配置足够的复制槽、WAL sender 和 worker；源连接须具备认证、表读取以及复制和发布所需权限。

### 创建与检查镜像

源表 DDL 提交后，在可写会话中以独立命令创建镜像：

```sql
CREATE TABLE trades (id bigint PRIMARY KEY, symbol text, price real);
CALL mooncake.create_table('trades_analytics', 'trades');
INSERT INTO trades VALUES (1, 'AMZN', 207), (2, 'AMZN', 210);
SELECT symbol, avg(price) FROM trades_analytics GROUP BY symbol;
SELECT * FROM mooncake.list_tables();
CALL mooncake.create_snapshot('trades_analytics');
CALL mooncake.optimize_table('trades_analytics', 'full');
```

写入应发往源表，镜像不可写。远程源使用 `src_uri` 参数；新鲜读取与快照以源服务器的 WAL 位置同步。外部 Iceberg 读取者只看到已发布快照，本地查询还可读取缓冲数据。

### 持久性与升级

0.3.5 包含从 0.3.0 至 0.3.4 直接升级的脚本。使用 0.3.0 时，请先完成下文的 WAL 保护步骤再更换二进制文件。备份数据库和镜像存储，安装匹配的包，检查 `mooncake.extension_repository` 并重启 PostgreSQL。逐库更新旧版 `pg_duckdb`。使用旧扫描器的会话退出后，逐个刷新缓存至 0.0.6。如果依赖已是 1.2.3 或更高的兼容版本，跳过第一条语句。

```sql
ALTER EXTENSION pg_duckdb UPDATE TO '1.2.3';
SELECT duckdb.raw_query(format('FORCE INSTALL mooncake FROM %L', current_setting('mooncake.extension_repository')));
```

重新连接后再更新镜像扩展，并检查两个扩展的 SQL 版本。

```sql
ALTER EXTENSION pg_mooncake UPDATE TO '0.3.5';
SELECT extname, extversion FROM pg_extension WHERE extname IN ('pg_mooncake', 'pg_duckdb');
```

用于备份或迁移前，须为每个镜像重新创建快照。从基于 WAL 的 0.3.0 升级时，先停止源写入，在旧二进制下逐一比较镜像与源并验证快照，再干净停止 PostgreSQL；启动新 worker 前须完整备份存储，并离线保留旧 `_wal`。应遵循 tag 中逐库升级步骤；新快照无法补回已经丢失的旧 WAL。无法验证的镜像应从权威源重建。

### 存储与生命周期

采用物理备份或流复制备库时，应在创建镜像前将 `mooncake.data_directory` 放在 `PGDATA` 外，为每个实例使用私有存储并单独备份。逻辑转储不会保存 Moonlink 数据或复制状态；源连接字符串和元数据文件也须妥善保护。

重命名或删除含镜像的数据库前，应删除镜像并提交，再在 worker 可用时执行 `SELECT mooncake._reconcile_drops()`。初始化会为已有叶分区设置完整副本标识，后续分区变更须另行处理。应监控复制槽延迟与保留 WAL，并在丢弃源数据前验证清理结果。

### 0.3.5 的镜像导出

0.3.5 支持直接对镜像执行 `COPY TO`，并检查列权限。如果导出需要逐行过滤或可能包含继承子表的行，操作会被拒绝。可将导出数据装入列定义匹配的普通可写表。镜像拒绝 `COPY FROM`。灾难恢复时，请先还原源表，再重建镜像。

```sql
COPY trades_analytics (id, symbol, price) TO STDOUT WITH (FORMAT csv, HEADER);
```
