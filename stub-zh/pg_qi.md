## 用法

来源：

- [README.md](https://github.com/baremonconsulting/pg_qi/blob/de2a4628af066f1880003db83f8fe27b88680c88/README.md)
- [pg_qi.control](https://github.com/baremonconsulting/pg_qi/blob/de2a4628af066f1880003db83f8fe27b88680c88/pg_qi.control)
- [sql/pg_qi--0.0.1.sql](https://github.com/baremonconsulting/pg_qi/blob/de2a4628af066f1880003db83f8fe27b88680c88/sql/pg_qi--0.0.1.sql)
- [docs/public-beta.md](https://github.com/baremonconsulting/pg_qi/blob/de2a4628af066f1880003db83f8fe27b88680c88/docs/public-beta.md)
- [docs/configuration.md](https://github.com/baremonconsulting/pg_qi/blob/de2a4628af066f1880003db83f8fe27b88680c88/docs/configuration.md)
- [SECURITY.md](https://github.com/baremonconsulting/pg_qi/blob/de2a4628af066f1880003db83f8fe27b88680c88/SECURITY.md)

`pg_qi` 是通过 pg_duckdb 执行查询的实验性策略层。公开的 0.1.0-beta.1 版本保留 SQL 版本0.0.1，加入了默认关闭的验证式路由。测试版评估目标为 Linux x86_64、PostgreSQL18.7 和固定修订的补丁版提供方。

### 安装与观察

将 pg_duckdb 放在 pg_qi 之前追加到预加载列表，然后重启。由管理员安装两个扩展：

```ini
shared_preload_libraries = 'pg_duckdb,pg_qi'
```

```sql
CREATE EXTENSION pg_duckdb;
CREATE EXTENSION pg_qi;
SELECT qi.version(), qi.is_preloaded();
SHOW pg_qi.routing_mode;
SET pg_qi.routing_mode = 'shadow';
SELECT count(*) FROM pg_catalog.pg_class;
SHOW pg_qi.decision_snapshot;
SHOW pg_qi.select_evidence;
```

`pg_qi.routing_mode` 支持 off、shadow 与 qualified。shadow 只观察保留的下游计划，不委派执行。应在同一连接中读取两份快照，并核对后端实例、代次和事件序号；其他语句的记录不能证明本次执行行为。

### 验证式执行

原版 pg_duckdb1.2.2 没有所需的提供方接口。委派执行需要上游补丁版 pg_duckdb1.2.2/DuckDB2.0.1，以及针对确切二进制完成校准的站点模块。每次执行都必须通过适用性、正确性和实测收益检查；提供方、校准或容量缺失时继续使用 PostgreSQL 计划。

文档配置使用 `duckdb.threads = 1`、`duckdb.async_threads = 0`、有限的进程地址空间上限、DuckDB 内存上限及站点容量租约。pg_qi 必须位于预加载库末尾；竞争的规划器或路径钩子会阻止委派。查询需要 duckdb.postgres_role 对应权限，游标必须为 NO SCROLL。

`pg_qi.qualified_evidence` 向超级用户会话提供最近一次决策。通用钩子及 CI 兼容范围为 PostgreSQL16–19，19已固定至最终发行版；这一范围大于测试版验证式执行目标。仅供测试的 pg_qi_spike_test 组件不属于生产安装。

### 故障与升级边界

替换任一组件前应关闭路由，并重新完成针对确切二进制的验证。委派查询可能在磁盘溢写时失败；授予服务器文件角色会改变安全边界，不能作为常规绕过方法。应检查错误并回滚后再重试。保留原生计划用于准入回退，并不意味着可重放任意已部分执行的语句。
