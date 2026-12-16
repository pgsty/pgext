## 用法

来源：

- [PGSTY 1.4.2 源码包](https://repo.pigsty.io/ext/src/fsm_core-1.4.2.tar.gz)
- [fsm_core 1.5.0](https://github.com/pgfsm/fsm/releases/tag/fsm_core-v1.5.0)
- [fsm_core-1.5.0.zip](https://github.com/pgfsm/fsm/releases/download/fsm_core-v1.5.0/fsm_core-1.5.0.zip)
- [1.5.0 README](https://github.com/pgfsm/fsm/blob/fsm_core-v1.5.0/packages/database-src/README.md)
- [fsm_core 1.4.2](https://github.com/pgfsm/fsm/releases/tag/fsm_core-v1.4.2)
- [fsm_core-1.4.2.zip](https://github.com/pgfsm/fsm/releases/download/fsm_core-v1.4.2/fsm_core-1.4.2.zip)
- [README.md](https://github.com/pgfsm/fsm/blob/fsm_core-v1.4.2/packages/database-src/README.md)
- [fsm_core 1.4.1](https://github.com/pgfsm/fsm/releases/tag/fsm_core-v1.4.1)
- [fsm_core-1.4.1.zip](https://github.com/pgfsm/fsm/releases/download/fsm_core-v1.4.1/fsm_core-1.4.1.zip)

- [fsm_core-v1.4.0](https://github.com/pgfsm/fsm/releases/tag/fsm_core-v1.4.0)
- [20261203212416_fsm_core--1.3.1--1.4.0.sql](https://github.com/pgfsm/fsm/blob/fsm_core-v1.4.0/packages/database-src/supabase/migrations/20261203212416_fsm_core--1.3.1--1.4.0.sql)
- [fsm_core-1.4.0.zip](https://github.com/pgfsm/fsm/releases/download/fsm_core-v1.4.0/fsm_core-1.4.0.zip)

- [fsm_core-v1.3.1](https://github.com/pgfsm/fsm/releases/tag/fsm_core-v1.3.1)
- [README.md](https://github.com/pgfsm/fsm/blob/fsm_core-v1.4.0/packages/database-src/README.md)
- [fsm_core-1.3.1.zip](https://github.com/pgfsm/fsm/releases/download/fsm_core-v1.3.1/fsm_core-1.3.1.zip)

`fsm_core` 1.5.0 在 PostgreSQL 中保存有限状态机定义、实例、转换和事件历史。其 SQL 接口用于加载经过校验的 JSON、按名称和版本创建实例，并通过 `pgmq` 队列提交事件。

### 从 1.4.2 升级到 1.5.0

2026 年 12 月 15 日，PGSTY 为 EL9/10、Debian 和 Ubuntu 上的 PostgreSQL 15–19 提供了 1.4.2 包。升级扩展前，请确认服务器能找到上游 1.5.0 的文件。

```sql
SELECT version, installed
FROM pg_available_extension_versions
WHERE name = 'fsm_core' AND version = '1.5.0';
```

1.5.0 会把已分配给注销或心跳超时工作进程的待执行任务退回 `pending` 状态。`fsm_core.schedule_next_pending` 会跳过当前无人处理或所有匹配进程都满载的任务，继续调度后续任务。

先用 `SELECT fsm_core.version()` 确认当前版本为 1.4.2。由扩展管理的安装需先部署 1.5.0 文件，再执行 `ALTER EXTENSION fsm_core UPDATE TO '1.5.0'`。独立 SQL 安装请执行发行包中检查起始版本的 `fsm_core--1.4.2--1.5.0.sql`。升级后再次确认版本。

### 安装与配置

本版本要求 PostgreSQL 15 及以上，发布测试覆盖 15–18。必需扩展为 `ltree` 1.2+、`pgmq` 1.4.4+ 和 `pg_cron` 1.5+。将 `pg_cron` 加入现有 `shared_preload_libraries`，修改预加载配置后重启 PostgreSQL，并安装到 `cron.database_name` 指定的数据库。

安装匹配的扩展文件后，超级用户可以创建固定且不可迁移的 `fsm_core` 模式：

```sql
CREATE EXTENSION fsm_core CASCADE;
SELECT fsm_core.version();
```

安装会创建 `fsm_*` 角色及每五秒运行一次的 `fsm_schedule_all_pending` 调度任务。开放应用访问前，应检查角色成员关系、队列权限和调度器。`pg_jsonschema` 为可选依赖：如果它的校验函数存在于 `fsm_core` 中，加载器会报告模式问题，但不会仅凭该检查拒绝定义。

### 加载定义

先用上游编译器验证状态机，并将 JSON 设置到 psql 变量 fsm_json，再执行此调用。此调用按名称和版本载入定义。

```sql
SELECT fsm_core.load_fsm_from_json_v2(
  json_input        := :'fsm_json'::jsonb,
  root_node_text    := 'root',
  input_fsm_name    := 'creditCheck',
  input_fsm_version := 'v01'
);
```

同一名称和版本的并发加载由事务级咨询锁串行化。相同 JSON 会返回缓存定义；在已有名称和版本下提交不同 JSON 会报错。修改机器定义时应使用新版本。可选参数 input_dependent_children 用于记录子状态机依赖。

### 创建实例并发送事件

```sql
SELECT fsm_core.create_fsm_instance_from_name_v2(
  input_fsm_name    := 'creditCheck',
  input_fsm_version := 'v01',
  input_fsm_context := '{"applicant_id":"a-42"}'::jsonb,
  create_pgmq_queue := true
) AS creation_result
\gset
SELECT :'creation_result'::jsonb AS creation_status;
SELECT :'creation_result'::jsonb ->> 'fsm_instance_id' AS fsm_instance_id
\gset
```

返回的 JSON 包含 `fsm_instance_id`、`queue_created`、`send_event_result`、`message` 和 `extra_message`。提交工作前应检查这些字段，因为队列创建和初始事件发送失败可能记录在返回结果中。初始上下文与定义中的静态上下文进行浅合并，调用时提供的对象键优先。

对于此顶层状态机，发送其定义中声明的事件：

```sql
SELECT fsm_core.send_event_to_fsm_queue_with_event_logs_v2(
  input_fsm_instance_id            := :'fsm_instance_id'::uuid,
  input_fsm_instance_id_fsm_type   := 'fsm',
  input_fsm_instance_id_fsm_version := 'v01',
  input_event_name                 := 'APPROVE',
  input_event_action_type          := 'user',
  input_event_data                 := '{"approved_by":"manager"}'::jsonb,
  input_event_delay                := 0
);
```

该函数将事件入队并写入事件历史。本版本的签名已去掉旧的父队列参数。事件入队不代表工作进程已经处理它，应监控调度器活动、队列积压和实例状态。

### 对象与升级边界

`fsm_json`、`fsm_states` 和 `fsm_transitions` 保存定义；`fsm_instance` 保存实例；`fsm_instance_queue_event_logs` 记录队列事件。`resolve_state_value_v2` 和 `macrostep_v2` 提供较底层的状态解析和转换逻辑。优先使用经过核对的 v2 入口，并限制对安全定义者函数和底层表的访问。

### 1.3.1 版本升级

1.3.1 发布归档包含完整安装脚本及顺序执行的 1.2.0 → 1.3.0 → 1.3.1 升级脚本。应备份已有数据，检查 `fsm_core.version()`，并沿用原安装方式按顺序升级。通过扩展管理的安装应先放置匹配的升级文件，再执行 ALTER EXTENSION；独立 SQL 安装则顺序运行带版本检查的脚本。

1.3.1 补丁调整守卫条件求值、转换选择及宏步和工作进程行为。升级后应重新验证代表性的状态机定义与排队任务。

### 1.4.0 版本

1.4.0 为状态机定义增加终态输出与输出名称，并通过宏步与工作进程持久化传递完成输出。`fsm_core.macrostep_v2` 包含 output 值；处理完成事件的应用应检查新结果，并验证父子状态机完成流程。迁移扩展了工作进程归档函数签名，恢复其受限工作角色授权；不要覆盖为旧函数定义，也不要向 PUBLIC 授予执行权。

先备份数据库并检查 `fsm_core.version()`，按顺序完成此前升级后，再执行带版本保护的 1.3.1 到 1.4.0 步骤。发行 ZIP 包含安装与升级 SQL，以及实际 PGXN 控制文件和元数据。应保留现有扩展管理或独立 SQL 安装方式。

### 升级至 1.4.1

使用已发布的 PGXN SQL 归档，其控制文件要求 `ltree`、`pgmq` 与 `pg_cron`。仓库还包含依赖列表不同的 Rust 实现，不能用它的模板替代这一 SQL 发行版的契约。仅对正确起始版本应用所提供的 1.4.0 到 1.4.1 脚本，再核对 `fsm_core.version()`。脚本替换事件归档和调度例程，上线前应使用保留的实例与队列数据演练。

### 从 1.4.1 升级到 1.4.2

本版更新了事件归档、状态进入和 `fsm_core.macrostep_v2`。上游测试了 PostgreSQL 15–18，PGSTY 还验证了 PostgreSQL 19 上的升级。先查询 `fsm_core.version()`。对于通过扩展管理的 1.4.1，安装对应文件后在目标数据库中执行以下语句。

```sql
ALTER EXTENSION fsm_core UPDATE TO '1.4.2';
SELECT fsm_core.version();
```

使用独立 SQL 脚本安装时，按顺序完成前序升级，再执行发行归档中的 `fsm_core--1.4.1--1.4.2.sql`。它会在修改前检查起始版本。
