## 用法

来源：


- [README.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_guard/README.md)
- [Makefile](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_guard/Makefile)
- [CHANGES.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_guard/CHANGES.md)
- [src/pg_guard.c](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_guard/src/pg_guard.c)
- [Independent fork license](https://github.com/supatype/pg_guard/blob/ae9a81ce70bac61c7fa55035fdf7e3a0c74a109e/LICENSE)

`pg_guard` 3.1.0 是从 `supautils` 派生、仅需配置的加载库，采用独立库名与 `pg_guard.*` 参数，将部分超级用户操作委托给特权角色。它不创建 SQL 扩展对象，也没有 `CREATE EXTENSION pg_guard` 步骤。所审阅分支声明支持 PostgreSQL 13 及以上，并包含截至 PostgreSQL 18 的版本专用路径；Supatype 发行版面向 PostgreSQL 17。

### 显式委托操作

管理员安装匹配的库并配置委托边界。保留已有预加载项目，随后重启 PostgreSQL，使其在整个集群生效：

```ini
shared_preload_libraries = 'pg_guard'
pg_guard.privileged_role = 'platform_operator'
pg_guard.superuser = 'postgres'
pg_guard.privileged_extensions = 'hstore'
```

角色与授权需单独配置。库在允许的操作期间临时使用配置的超级用户，按文档分配所有权，随后恢复调用者。特权管理员也可以为指定角色配置 `session_preload_libraries`，它只在新会话中生效，不影响已有连接。

### 配置接口

特权角色可在扩展检查下管理发布、部分 FDW 与事件触发器。`pg_guard.privileged_role_allowed_configs` 委托列出的超级用户参数；`pg_guard.reserved_roles` 与 `pg_guard.reserved_memberships` 限制角色变更；`pg_guard.policy_grants` 与 `pg_guard.drop_trigger_grants` 委托部分表所有者操作。内嵌源码中的核心策略参数采用重载配置。

`pg_guard.extension_custom_scripts_path` 提供受信任的创建前后脚本；`pg_guard.extensions_parameter_overrides` 可替换扩展模式选择，`pg_guard.constrained_extensions` 检查最低 CPU、内存或可用磁盘要求。这些均属于特权执行路径，必须限制配置、脚本和已安装扩展文件的修改权限。

### 运行边界

特权角色创建的事件触发器会跳过超级用户和保留角色，也不会在受委托的发布、FDW 或扩展创建时触发。超级用户事件触发器另有所有权规则。不要假定所有 PostgreSQL 超级用户能力均被委托，也不要认为保留角色保护能够约束真正的超级用户。使用此云管理库前，应审阅完整策略及钩子间的相互影响。
