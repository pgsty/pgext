## 用法

来源：

- [Official release source](https://github.com/brunolnetto/pg_conduit/releases/tag/v0.2.0)

- [README.md](https://github.com/brunolnetto/pg_conduit/blob/512803b728735bf61088913d5eb4201870ef9a1b/README.md)
- [pg_conduit.control](https://github.com/brunolnetto/pg_conduit/blob/512803b728735bf61088913d5eb4201870ef9a1b/pg_conduit.control)
- [Makefile](https://github.com/brunolnetto/pg_conduit/blob/512803b728735bf61088913d5eb4201870ef9a1b/Makefile)
- [First public release](https://github.com/brunolnetto/pg_conduit/releases/tag/v0.1.0)
- [README.md](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/README.md)
- [pg_conduit.control](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/pg_conduit.control)
- [META.json](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/META.json)
- [Makefile](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/Makefile)
- [build_extension.sh](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/scripts/build_extension.sh)
- [13_public_api.sql](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/engine/13_public_api.sql)
- [LICENSE](https://github.com/brunolnetto/pg_conduit/blob/6cae6c495c30502b0ab17d0b3432ec8757df501d/LICENSE)

`pg_conduit` 0.2.0 按依赖图编排 SQL 任务，支持重试、补跑和运行监控。该发行版已在 PostgreSQL 14–16 上测试，通过 PGXS 生成带版本号的安装脚本。

### 安装与验证 DAG

安装扩展文件后，以超级用户执行 `CREATE EXTENSION`。`CASCADE` 会同时安装必需的 `dblink` 扩展。示例假设 `sales.refresh_day` 是已存在的任务例程，接受一个日期参数。

```sql
CREATE EXTENSION pg_conduit CASCADE;
SELECT conduit.validate_spec('{"name":"rollup","tasks":[{"task_name":"refresh","call_fn":"sales.refresh_day"}]}'::jsonb);
```

使用 `conduit.deploy` 提交验证后的清单，使用 `conduit.run` 启动运行，使用 `conduit.catchup` 补跑，并通过 `conduit.run_status` 排查任务失败。任务例程应能安全地对同一日期重试，事务由引擎管理。

### 调度与工作进程连接

手动运行无需预加载。若要定时运行，须在此数据库安装并配置 `pg_cron`。工作进程通过 `dblink` 连回同一数据库，以运行任务的角色完成认证。启用并行运行前，检查工作进程认证、例程权限和连接上限。

### 版本 0.2.0

公开 API 仍处于测试阶段，1.0 前可能变化。仅在没有运行中任务时升级。升级会将瞬态表改为写日志表，迁移任务尝试历史并回填遥测立方体；无法重建历史中未记录的中间尝试。已有调度任务会重新注册。

此版本增加协调者租约、时间线隔离及通过 `conduit.recover_runs` 显式恢复孤立任务的能力。只读查询可在备库执行，写入例程会拒绝备库。远程执行与多主运行需要按上游配置拓扑，并单独进行运行验证。已记录的升级及备份恢复测试覆盖 PostgreSQL 14–16。
