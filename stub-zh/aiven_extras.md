## 用法

来源：

- [1.1.22 的 Aiven Extras README](https://github.com/aiven/aiven-extras/blob/1.1.22/README.md)
- [1.1.22 的 control 模板](https://github.com/aiven/aiven-extras/blob/1.1.22/aiven_extras.control.in)
- [1.1.22 的构建版本](https://github.com/aiven/aiven-extras/blob/1.1.22/Makefile)
- [安装脚本与默认授权](https://github.com/aiven/aiven-extras/blob/1.1.22/sql/aiven_extras.sql)

`aiven_extras` 是由 Aiven 维护的一组窄权限包装接口，用于执行通常需要 PostgreSQL 高权限的操作。特权操作员安装后，符合条件的非超级用户可以管理部分逻辑复制对象、配置会话级 `auto_explain`、调整部分 pgaudit 设置，以及执行受控的 dblink 操作。它安装在固定的 `aiven_extras` schema 中，不会授予通用超级用户权限。

### 逻辑复制工作流

安装时需要服务器端的 `dblink` 动态库。发布端的复制连接需要具备 `REPLICATION` 权限的角色。表名应带模式名，包装函数只授权给需要它们的角色。

```sql
CREATE EXTENSION aiven_extras;

SELECT aiven_extras.pg_create_publication(
  'pub1', 'INSERT,UPDATE', 'public.foo', 'public.bar'
);

SELECT * FROM aiven_extras.pg_list_all_subscriptions();
```

逻辑复制接口包括 `pg_create_publication`、`pg_create_publication_for_all_tables`、`pg_create_subscription`、`pg_drop_subscription`、`pg_alter_subscription_enable`、`pg_alter_subscription_disable`、`pg_alter_subscription_refresh_publication`、`pg_list_all_subscriptions` 和 `pg_stat_replication_list`。创建订阅仍会执行网络访问与复制槽操作；包装函数不会让这些操作变成事务性的。

### 会话诊断

`auto_explain_load` 为当前会话加载 `auto_explain`，随后可用 `set_auto_explain_*` 系列函数只修改该会话的设置。

```sql
SELECT aiven_extras.auto_explain_load();
SELECT aiven_extras.set_auto_explain_log_min_duration('2000');
SELECT aiven_extras.set_auto_explain_log_analyze('on');
```

其他公开辅助函数包括 `claim_public_schema_ownership`、`dblink_record_execute`、`dblink_slot_create_or_drop`、`explain_statement`、`session_replication_role`、`set_pgaudit_parameter` 和 `set_pgaudit_role_parameter`。

### 运维注意事项

- 在 PostgreSQL 15–18 上全新安装 `1.1.22` 后，`PUBLIC` 对该模式有 `USAGE` 权限，但不能执行任何 `SECURITY DEFINER` 函数，包括 `auto_explain_load` 和 `pg_list_all_subscriptions`。按需逐个授予执行权限。
- 在 PostgreSQL 15 上，创建、启用和停用订阅的三个包装函数也受此限制。PostgreSQL 16–18 默认允许调用这三个函数，但它们以 `SECURITY INVOKER` 运行，调用者仍需具备底层操作权限。优先使用原生 `CREATE SUBSCRIPTION`。
- 订阅连接字符串可能包含凭据。不要让它们进入日志、查询历史或错误报告管道，并优先采用服务商支持的密钥处理方式。
- 启用计划分析可能增加执行开销，并在日志中暴露查询文本或值。应选择性使用 `auto_explain`，尤其是在启用分析时。
