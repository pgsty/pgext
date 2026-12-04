## 用法

来源：

- [README.md](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/README.md)
- [CHANGELOG.md](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/CHANGELOG.md)
- [pg_index_steward.control](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/pg_index_steward.control)
- [LICENSE](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/LICENSE)
- [Makefile](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/Makefile)
- [pg_index_steward--0.1.0.sql](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/sql/pg_index_steward--0.1.0.sql)
- [pg_index_steward--4.8.0--4.9.0.sql](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/sql/pg_index_steward--4.8.0--4.9.0.sql)
- [steward.c](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/src/steward.c)
- [pg-index-steward](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/bin/pg-index-steward)
- [install.sh](https://github.com/cuipengdba/pg-index-steward/blob/v4.9.0/install.sh)

`pg_index_steward` 4.9.0 根据自然流量统计生成索引建议，并通过独立的 Python 3/libpq 执行器运行受控 DDL。PGXS C 扩展支持 PostgreSQL 14–19，要求 `pg_stat_statements`，并将随附的 HypoPG 1.4.5 编译进自身库，无需单独安装 HypoPG 扩展。

### 先观察，再启用变更

保留已有预加载项，加入两个库并重启。下面的配置明确关闭自动索引变更：

```ini
shared_preload_libraries = 'pg_stat_statements,pg_index_steward'
pg_index_steward.auto_create = off
pg_index_steward.auto_drop_existing = off
pg_index_steward.auto_drop_managed = off
pg_index_steward.maintenance_window = '23:00-06:00'
```

```sql
CREATE EXTENSION pg_stat_statements;
CREATE EXTENSION pg_index_steward;
SELECT * FROM index_steward.settings();
SELECT * FROM index_steward.status();
SELECT * FROM index_steward.recommendations ORDER BY id DESC LIMIT 30;
```

只能由超级用户安装，模式固定为 `index_steward`。已安装的 `pg-index-steward --observe-only --once` 执行器只记录观察结果，不执行变更。使用受保护的 libpq 连接配置，`--libpq` 指定本机客户端库。只有 SQL 对象不会启动调度。执行器需要读取工作负载和修改目标表的权限，上游初始配置使用实例管理员。PUBLIC 访问受限，可为只读状态函数单独显式授权。

代码默认值与示例不同：`pg_index_steward.auto_create` 和 `pg_index_steward.auto_drop_managed` 开启，`pg_index_steward.auto_drop_existing` 关闭。配置可重载，默认窗口按数据库会话时区为 23:00–06:00，每 15 分钟轮询。

### 候选、队列与证据

解析器分析支持的带模式限定单表 SELECT 及 UNION 分支。普通表候选默认限于默认表空间中 1 MiB–5 GiB 的表。单层原生分区表可通过 `index_steward.queue_partition_index` 显式排队，分步创建父索引定义、并发创建子索引并挂接。显式 TimescaleDB 索引任务现支持获准的本地超表，包括符合条件的单列 BRIN 候选。`policy.timescale_discovery` 默认仅建议，自动执行要求显式设置执行策略。逐块创建索引可能阻塞当前块的写入。

每个实例串行维护，每轮默认执行一项 DDL；`policy.ddl_per_cycle` 可设为 1–10，仍受相同维护窗口与每日限额约束。持久化队列重新检查对象、索引重叠、可用磁盘、事务、复制和剩余窗口时间；受阻任务保留重试时间。`index_steward.retry_job` 可重试已核查的失败任务。`index_steward.policy` 控制暂停、允许的模式和表、每日限额及超时。

虚拟索引评估在执行器连接中使用普通 EXPLAIN，完成后清理。只应在 `index_steward.plan_samples` 登记可信查询和绑定值。`index_steward.index_portfolio`、`index_steward.relation_hotspots` 和 `index_steward.table_health` 分别显示候选覆盖、工作负载和表健康状态。判定结果比较自然流量，不能证明因果关系。`index_steward.approve_rollback` 将已核查的回退排队，`policy.auto_rollback` 默认关闭。回退完成后会暂停该库的自动队列。

### TimescaleDB 与 Hypercore 边界

文档列出的组合为 PG14 配 TimescaleDB 2.8.0/2.19.3、PG15 配 2.19.3，以及 PG16–18 配 2.32.1。PG19 要求试验性 TimescaleDB 构建并启用 `policy.timescale_experimental`。用 `index_steward.timescale_pair_status()` 检查组合，以 `index_steward.queue_timescale_index` 批准候选。旧版混合压缩处理要求单独显式启用策略并审查。

PG16–18 与 TimescaleDB 2.32.1 上的 Hypercore 变更要求超表白名单和 `policy.hypercore_changes`。稀疏配置、元数据重建及布局变更分别使用不同队列操作。可选的分阶段验证会等待可比较的自然流量后再继续，样本不足时任务保持等待。`index_steward.approve_hypercore_rollback` 请求已审查的布局回退，并非扩展降级。

Timescale 清理拥有独立策略开关，分块集合变化会重新计时，副本仅可包含已登记且证据完整的直连物理备库。这些路径仍受维护窗口、锁、磁盘、复制及工作负载检查约束。

### 集群调度与附加策略

4.0.0 支持一个执行器轮转维护同一实例中的多个数据库。集群模式在 PGDATA 中持久化 UTC 每日限额和轮转状态，并使用本地实例锁；它不能替代跨实例的主备隔离。应审查集群配置，并在执行器重启时保留状态文件。实例级数据盘、WAL 盘可用空间和复制槽阈值仍会限制 DDL。

重复出现的周期性使用可保护索引最长 730 天，使其不被清理。可选的覆盖索引建议要求表白名单、虚拟通用和自定义计划中的 Index Only Scan 证据、至少 20% 的估算成本改善，以及写入速率限制。计划估算和近期未使用都不能证明生产变更一定安全有效。暂时受阻的任务继续重试，`retry_limit` 是告警阈值，不是永久放弃重试的次数。

自动或批量 Hypercore 验证、回退采用独立的显式启用策略，默认关闭。原有的显式批准、工作负载比较以及回退后暂停等保护仍然适用。完整顺序 SQL 链以 `4.8.0--4.9.0` 结束，不应假定存在从 3.28.0 直接到 4.9.0 的脚本。

### 清理、恢复与升级

删除至少要求连续 60 天的闲置观察。超过 24 小时的采样间隔、扫描数增加、重启、统计重置或定义变化都会重新计时。保护范围包括约束、唯一和主键索引、外键查找路径、复制身份、表达式或部分索引以及非 B-tree 索引。存在复制时，承担读流量的直连物理副本必须全部通过 `policy.replica_services` 纳入观察；无法完整观察读流量的拓扑应关闭自动删除。

删除前应从 `index_steward.jobs` 保存重建 DDL。`index_steward.set_paused(true)` 暂停新的数据库变更；停止执行器可停止新工作，应用名为 `pg-index-steward` 的在途 DDL 仍须单独检查。主备切换仍要求应用既有的旧主隔离流程；出现新 WAL 时间线时会等待宽限期，并重建闲置观察基线。

升级时先停止执行器并备份，安装匹配文件后重启 PostgreSQL 以加载新库，再逐个更新目标数据库：

```sql
ALTER EXTENSION pg_index_steward UPDATE TO '4.9.0';
SELECT * FROM index_steward.status();
```

提供的顺序 SQL 链从 0.1.0 开始，保留已有策略和任务。恢复执行器前应确认配置与状态；整个扩展降级需要升级前的数据库备份及匹配的安装文件。

### 4.1–4.9 的策略与验证状态

后续版本扩展了连接、排序与覆盖索引建议及其自动创建路径，仍要求明确的执行策略、至少 20% 的估算改善，以及表写入预算。覆盖索引不会自动证明旧索引可以删除；旧索引保护和既有清理观察期仍然适用。集群调度持久化公平轮转状态，时序路径改进了重试与预算处理。

4.9.0 是本轮按数字版本选出的最新发布。上游报告发布前 CI 通过，但标签工作流在 PG14 x86_64 队列断言处失败两次，原因尚未解决；大规模与 72 小时验证也未完成。应先观察、再在测试环境验证显式启用的 DDL，不能将公开发布等同于所有支持组合均已验收。
