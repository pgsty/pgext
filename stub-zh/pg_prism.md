## 用法

来源：

- [0.1.11 release](https://github.com/yjhatfdu/pg_prism/releases/tag/v0.1.11)


- [README.md](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/README.md)
- [pg_prism.control](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/pg_prism.control)
- [VERSION](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/VERSION)
- [install.md](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/docs/install.md)
- [query-routing.en.md](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/docs/query-routing.en.md)
- [operations.en.md](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/docs/operations.en.md)
- [pg_prism--0.1.7--0.1.8.sql](https://github.com/yjhatfdu/pg_prism/blob/v0.1.11/sql/pg_prism--0.1.7--0.1.8.sql)

`pg_prism` 异步维护 PostgreSQL Heap 表的 DuckDB 镜像，报表沿用现有连接、表名和 SQL，写入仍在 PostgreSQL 中完成。发行版 0.1.11 有意使用扩展 SQL 版本 0.1.8。该初始版本要求带 Prism 适配补丁的 `pg_duckdb` 1.2.2、DuckDB 2.0.1 及经过签名的 Quack/httpfs 组件，不能任意替换为原版适配器。

### 启用镜像

所核对构建覆盖 PostgreSQL 18.7 和 19.0。保留现有预加载项，加入两个模块并重启。PostgreSQL 18 要求逻辑 WAL；每个启用数据库须分配一个复制槽，以及数据库工作进程和启动器所需的工作进程容量。

```ini
shared_preload_libraries = 'pg_duckdb,pg_prism'
wal_level = logical
```

以超级用户连接 UTF-8 数据库：

```sql
CREATE EXTENSION pg_prism CASCADE;
CREATE TABLE public.orders (id bigint PRIMARY KEY, amount bigint NOT NULL);
INSERT INTO public.orders VALUES (1, 10), (2, 20);
SELECT prism.create_mirror('public.orders');
SELECT source, state, reason FROM prism.status;
```

等待镜像报告就绪后，使用独立的自动提交报表连接：

```sql
SET prism.enabled = on;
EXPLAIN SELECT sum(amount) FROM public.orders;
SELECT sum(amount) FROM public.orders;
```

路由成功的计划显示 `PrismMirrorScan`。`prism.enabled` 默认关闭，开启后允许回退到 PostgreSQL；`prism.require_mirror` 则使不支持或不可用的镜像读取直接失败。试验性的 `prism.cost_based_routing` 也默认关闭。普通读取角色需要源表权限，以及 `duckdb.postgres_role` 指定角色的成员资格；需要等待函数时须另行授权。

### 一致性与适用范围

镜像支持永久、独立的 Heap 表，要求受支持的列类型、不可延迟主键及默认复制身份。业务提交不等待镜像应用。依赖事务快照或行级安全的读取留在 PostgreSQL；镜像不能替代事务自身的快照。

提交后需要报表读到相应变更时，先获取提交后的 WAL 位置，再在报表连接调用 `prism.wait_until_applied(pg_lsn, integer)`，超时参数以毫秒计，并检查布尔返回值。会话设置、预备计划和 `prism.min_lsn` 属于物理连接，连接归还池前应重置请求专用状态。

### 监控与恢复

`prism.status` 显示各表状态，`prism.node_status` 显示工作进程和保留 WAL。默认复制槽限额为 10 GB，超限后工作进程暂停并释放复制槽，须按文档显式恢复或重建。源表定义变化也可能要求重建。

镜像文件默认位于 PGDATA 外的同级目录，PostgreSQL 操作系统用户需要写权限；普通 PostgreSQL 基础备份不包含这些文件。满足逻辑解码及反馈要求时，物理备库可建立独立本地镜像。应将镜像视为可重建的分析副本，并在重启、恢复或故障转移后验证就绪状态。

### 发行版 0.1.10

符合条件的报表查询可先在 DuckDB 聚合已镜像的事实表，再由 PostgreSQL 关联未镜像的字典表。支持的改写保留聚合过滤、HAVING、精确平均值及左连接 NULL 分组语义，并扩展部分百分位、日历和不区分大小写的报表表达式支持。这不表示任意连接或表达式都可下推，须检查 EXPLAIN 与路由参考。

从 0.1.9 升级时，应停止 PostgreSQL，安装同时替换两个模块的匹配包，再重启并检查镜像就绪状态。SQL 扩展版本仍为 0.1.8，仅执行 SQL 升级不能替换原生模块。

### 发行版 0.1.11

CDC 按源表分批，通过 INSERT、DELETE 或基于完整主键的 MERGE 应用变更。real 和 double precision 列的正零与负零比较相等，因此仅改变零符号的更新可能在镜像中保留原符号。SQL 版本仍为 0.1.8，带补丁的适配器仍为 1.2.2。升级须在停止/重启服务器期间同时替换两个原生模块，再验证镜像就绪状态与路由；仅执行 SQL 升级不会安装这些变化。
