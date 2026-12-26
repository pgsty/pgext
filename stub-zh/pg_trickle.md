## 用法

来源：

- [README.md](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/README.md)
- [pg_trickle.control](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/pg_trickle.control)
- [CHANGELOG.md](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/CHANGELOG.md)
- [UPGRADING.md](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/docs/UPGRADING.md)
- [pg_trickle--0.108.3--0.109.0.sql](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/sql/pg_trickle--0.108.3--0.109.0.sql)
- [pg_trickle--0.109.0--0.110.0.sql](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/sql/pg_trickle--0.109.0--0.110.0.sql)
- [sql/pg_trickle--0.110.0--0.111.0.sql](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/sql/pg_trickle--0.110.0--0.111.0.sql)
- [Cargo.toml](https://github.com/trickle-labs/pg-trickle/blob/ec724ccff321db9487e401afcbbb2fe47c650443/Cargo.toml)
- [0.108.3 migration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.108.2--0.108.3.sql)
- [0.108.2 migration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.108.1--0.108.2.sql)
- [sql/pg_trickle--0.108.0--0.108.1.sql](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.108.0--0.108.1.sql)
- [Version 0.108.2 README](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/README.md)
- [SQL reference](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/SQL_REFERENCE.md)
- [Configuration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/CONFIGURATION.md)
- [GUC catalog](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/GUC_CATALOG.md)
- [Upgrade guide](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/docs/UPGRADING.md)
- [Control file](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/pg_trickle.control)
- [0.107.0 to 0.108.0 migration](https://github.com/trickle-labs/pg-trickle/blob/ce709f06327b4801f79fc48934bc96107b450907/sql/pg_trickle--0.107.0--0.108.0.sql)

`pg_trickle` 0.111.0 在 PostgreSQL 18 上维护流式表：由 SQL 查询定义、可以常规查询的数据表；在支持时增量刷新，也可全量重算。流式表可依赖其他流式表，形成依赖图，同时支持在同一事务中维护结果。

### 启用扩展

将 `pg_trickle` 追加到 `shared_preload_libraries` 后重启 PostgreSQL，再以超级用户身份安装。应根据部署规模配置后台工作进程池；上游示例使用八个工作进程。

```ini
shared_preload_libraries = 'pg_trickle'
max_worker_processes = 8
```

```sql
CREATE EXTENSION pg_trickle;
```

`pg_trickle.cdc_mode` 默认为 `trigger`，事务内的变更捕获不需要逻辑 WAL 或复制槽。显式选择 `auto` 时先使用触发器，符合条件的源表随后可切换到带接收确认的 WAL 捕获。显式选择 `wal` 后，若准入检查或逻辑解码前置条件不满足，也会回退到触发器。不同方式的写入开销与运维要求不同。

### 创建并刷新流式表

```sql
CREATE TABLE orders (id bigint PRIMARY KEY, region text, amount numeric);
SELECT pgtrickle.create_stream_table(
    name => 'regional_totals',
    query => 'SELECT region, SUM(amount) AS total, COUNT(*) AS cnt FROM orders GROUP BY region',
    schedule => '30s',
    refresh_mode => 'AUTO'
);
INSERT INTO orders VALUES (1, 'east', 10);
SELECT pgtrickle.refresh_stream_table('regional_totals');
SELECT * FROM regional_totals;
```

`initialize` 默认为 true，因此创建时会填充结果。`schedule` 接受时间间隔、`@hourly` 等 cron 表达式，或默认的 `calculated`，从下游依赖者继承刷新周期。`AUTO` 在可行时选择差分维护，也可回退为全量刷新。`DIFFERENTIAL` 会拒绝无法增量维护的查询；`FULL` 会清空并重新加载结果。

`IMMEDIATE` 在基表写入事务内使用语句级触发器，不使用 WAL 捕获，并拒绝实际生效的显式 WAL 请求。连接、聚合、子查询、递归查询等应遵循文档中的查询准入规则；支持某类语法不代表所有 SQL 表达式都能进行差分维护。

### 生命周期与监控

`pgtrickle.alter_stream_table` 修改定义或刷新策略，`pgtrickle.drop_stream_table` 删除托管表。恢复或管理员 DDL 导致捕获设施缺失时，`pgtrickle.repair_stream_table` 可修复设施并重置维护状态。应使用生命周期 API，不要直接写入托管流式表或在其上使用外键。

```sql
SELECT * FROM pgtrickle.pgt_status();
SELECT * FROM pgtrickle.health_check();
SELECT * FROM pgtrickle.dependency_tree();
SELECT * FROM pgtrickle.explain_st('regional_totals');
```

生命周期函数要求显式执行授权并检查所有权；全局管理操作仅限扩展所有者或超级用户。接受任意 SQL 的辅助函数保留调用者权限。捕获触发器会增加源表写入工作量，刷新失败可能导致变更缓冲积压，因此应监控健康状态与存储，不应将刷新周期视为严格的新鲜度保证。

### 外部协调与结果增量

`orchestration_mode` 可选择 `MANAGED` 调度或 `EXTERNAL` 协调，外部协调不能与即时维护同时使用。`pgtrickle.integration_capabilities` 公布可用接口契约；0.108.0 提供 Graph V1 的 1.2 版和 Delta V1 的 1.1 版。

`pgtrickle.output_delta_consumer_status` 报告消费者状态，`pgtrickle.validate_output_delta_consumer` 检查消费者能否恢复。`pgtrickle.request_output_delta_resnapshot`、`pgtrickle.begin_output_delta_resnapshot` 和 `pgtrickle.ack_output_delta_resnapshot` 管理基线重建。重新获取快照时，会校验数据库实例身份、输出契约摘要和行标识版本。推进外部投递前应遵循 SQL 参考中的准确签名与确认协议。

### 升级至 0.108.2

先安装新的库和扩展文件，再执行随版本提供的迁移：

```sql
ALTER EXTENSION pg_trickle UPDATE TO '0.108.2';
SELECT * FROM pgtrickle.output_delta_consumer_status();
```

升级保留消费者、游标、批次和类型化载荷，并新增快照重建校验。0.106.1 可通过随包提供的 0.107.0 迁移继续升级。恢复投递前应逐一验证消费者；出现 `INVALIDATED` 或 `RESNAPSHOT_REQUIRED` 时，必须创建并确认新的基线。0.105.2 及以前的部分版本存在文档列明的特定查询形态差分结果错误；升级不会自动修复已经物化的错误行。适用时应按升级指南进行比较和修复。

### 0.108.1 版本变化

本补丁修复上游 FULL 刷新或截断后下游 `IMMEDIATE` 表未及时更新的问题，支持恢复缺失的变更缓冲区，并修复源模式变更后的意外挂起及标量子查询增量刷新。同时增加 PostgreSQL 18.6 支持。安装匹配文件后执行 `ALTER EXTENSION pg_trickle UPDATE TO '0.108.2'`，并检查依赖流表结果及变更捕获状态。

### 0.108.2 与行身份 V3

0.108.2 的迁移通过 `pgtrickle.encode_row_id_v3` 修复空格填充字符类型的身份编码。已有流表会被标记为需要重新初始化，在受保护的 FULL 重建完成前阻止差分维护。现有输出增量消费者及持久游标被保留，但消费者会进入 `RESNAPSHOT_REQUIRED`，旧的重新快照令牌会被清除。恢复外部消费前必须建立并确认新基线，外部刷新客户端还须获取新的图契约摘要；应为全量重新计算预留资源，并在升级后核对维护结果。迁移替换捕获哨兵，但保留排队的变更行。

### 0.108.3 版本

0.108.3 修复投影省略来源主键时 FULL 与 DIFFERENTIAL 刷新的行身份不一致问题，也覆盖可见值重复的来源行。UNION ALL 快速路径现在只用于完整的 UNION ALL 查询。执行 `ALTER EXTENSION pg_trickle UPDATE TO '0.108.3'` 后，使用 `pgtrickle.refresh_stream_table` 为每张标记为待初始化的流表执行受保护的 FULL 刷新；差量维护会等待重建完成，排队的 CDC 变化会保留。恢复外部投递前仍需检查输出增量消费者状态与必要的基线。

### 升级至 0.110.0

0.110.0 在来源未变化时减少了不必要的写入。最初安装 0.108.3 或更早版本的数据库，即使已经升级到 0.109.0，本次升级仍可能替换 `__pgt_row_id` 上包含过宽列的覆盖索引。需预留时间获取各受影响流表的独占锁。

请安排维护窗口。安装匹配的动态库和 SQL 文件，包括途经 0.109.0 的迁移脚本，重启 PostgreSQL 以载入新的预加载库。暂停并发写入。对于已预加载的实例，执行 `SELECT pgtrickle.quiesce(60)` 并确认刷新已停止。执行 `ALTER EXTENSION pg_trickle UPDATE TO '0.110.0'`，迁移脚本会自动调用 `pgtrickle.rebuild_row_id_indexes()`。提交后执行 `SELECT pgtrickle.resume_all()` 并确认刷新恢复。

### 从 0.110.0 升级至 0.111.0

0.111.0 减少空闲流表的调度开销，并改进并发写入期间按键连接的增量刷新。此步迁移的 SQL 为空，目录结构保持不变。先安装匹配的动态库和迁移文件。通过 `shared_preload_libraries` 加载时必须重启 PostgreSQL。确认工作进程已加载新库后，在各目标数据库执行 `ALTER EXTENSION pg_trickle UPDATE TO '0.111.0'` 并检查刷新状态。更早的版本仍需遵循相应的迁移步骤。
