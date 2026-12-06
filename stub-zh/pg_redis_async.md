## 用法

来源：

- [0.0.2 to 0.0.3 SQL](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/sql/pg_redis_async--0.0.2--0.0.3.sql)


- [README.md](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/README.md)
- [pg_redis_async.control](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/pg_redis_async.control)
- [Cargo.toml](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/Cargo.toml)
- [README.zh-CN.md](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/README.zh-CN.md)
- [acceptance.md](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/docs/acceptance.md)
- [lib.rs](https://github.com/aiyou178/pg_redis_async/blob/v0.0.3/src/lib.rs)
- [release](https://github.com/aiyou178/pg_redis_async/releases/tag/v0.0.3)

`pg_redis_async` 0.0.3 是面向独立 Redis 目标进行事务性投递的初始 Rust/pgrx 扩展。持久化发件箱记录刷新请求，提交后由原生工作进程针对当前已提交状态执行已注册 SQL 投影。投递采用至少一次语义，业务提交不等待 Redis。

### 启用指定目标

运行服务器与构建环境都须满足 PostgreSQL 15.10+、16.6+、17.2+、18.7+ 或 19.x。保留已有预加载项，配置目标业务数据库后重启。启动器不连接数据库；仅为允许的目标数据库启动发送进程。

```ini
shared_preload_libraries = 'pg_redis_async'
pg_redis_async.databases = 'appdb'
```

每个集群创建一次受限发送角色，并在允许的各数据库中由超级用户安装不可迁移扩展：

```sql
CREATE ROLE redis_async_sender NOLOGIN;
CREATE EXTENSION pg_redis_async;
SELECT redis_async.add_destination('cache', '{"host":"redis.example.internal",
  "security":{"auth":"none"},"min_pool_size":1,"max_pool_size":4,
  "options":{"max_inflight_batches":4}}');
SELECT fence_key FROM redis_async.stats('cache');
```

替换端点并明确选择认证：`security.auth` 为 `acl` 时需要 `username` 与 `password`，为 `password` 时只需密码，为 `none` 时跳过 Redis AUTH。示例使用无 AUTH 的已验证 TLS，并非明文连接。TLS 默认 `verify_full`；私有根证书使用 `ca_certificate`，mTLS 还需 `client_certificate` 与 `client_key`。明文 TCP 必须显式设置 `tls_mode: "disabled"`。每个业务数据库保存自己的目标及安全配置；新数据库初始暂停，新目标初始禁用。

通过 `redis_async.set_destination_security('cache', $1::jsonb)` 轮换安全设置，以绑定参数传入完整对象。该连接的 `log_parameter_max_length` 与 `log_parameter_max_length_on_error` 应设为 `0`，并检查代理及审计日志。私有凭据表不进入逻辑转储，但特权读取者、WAL、副本及物理备份仍可能接触密钥。

在隔离的 Redis 键空间中，对返回的隔离键仅初始化一次，值为二十位零，使用 NX 且不设 TTL。保护隔离键前缀不被其他写入者修改，并使用 noeviction 或仅淘汰带过期时间键的策略。键丢失或快照回退后，不能重置已有隔离键；应隔离旧会话，并使用新目标身份重建。

### 注册投影并入队

应用负责源表、触发器、缓存键与路由。投影函数签名为 `(logical_key text, context jsonb) RETURNS jsonb`，返回文档规定的有界操作计划。通过 `register_projector`、`configure_projector_policy` 和 `activate_projector` 绑定不可变版本、获准入队的角色、明确目标名及键前缀。仅授予发送角色 CONNECT、模式 USAGE、投影 EXECUTE 和必要的源表 SELECT，不授予超级用户或绕过 RLS 的权限。

完成隔离键及可安全重试的商品投影配置后，以 `redis_async.set_enabled('cache', true)` 启用目标，并以 `redis_async.request_worker_start()` 请求数据库发送进程。以下 psql 示例假定应用表和投影已存在：

```sql
BEGIN;
UPDATE app.product SET name = 'tea' WHERE id = 42;
SELECT redis_async.enqueue('cache', 'product', '42');
SELECT redis_async.transaction_receipts(ARRAY['cache']) AS tickets
\gset
COMMIT;
SELECT (redis_async.wait_synced(:'tickets'::redis_async.receipt[], 2000)).*;
```

在相关 DML 后入队。事务及保存点回滚会删除对应队列任务。等待可在同一数据库、相同会话用户或获准收据读取者的另一连接执行。应等待所有目标的精确收据，序列顺序和最大值不代表提交顺序屏障。

### 投递与运维

已应用收据表示 Redis 成功响应且 PostgreSQL 提交了确认，不保证值仍存在于 Redis，也不保证已进入其持久化文件或副本。投影必须容忍重试，响应丢失会重新执行投影。Lua 可防止交错执行，但运行时错误仍可能留下部分写入。JSON.SET 计划要求目标支持该命令。

使用 `stats()` 和 `database_stats()` 检查状态，重放或退役死信前应先审查。默认配额耗尽会以 SQLSTATE 53000 阻止业务事务；显式启用 fail-open 后可能返回 NULL 或空收据，或忽略新增的不同 dirty key。已应用收据默认保留 24 小时、退役收据默认七天，均可配置；超出保留期的票据可能变为未知。

维护目标前应暂停、提交并等待静止令牌。离线升级或删除扩展前，停止新入队，处理或退役任务，提交 `request_worker_stop()`，以 `wait_worker_stopped(token)` 等待，移除数据库允许项并重载。提升新主库前必须隔离旧 PostgreSQL 主库。逻辑恢复后初始暂停，使用新的安装身份且不带旧收据。

### 合并刷新与 0.0.3 升级

投影函数必须固定 `search_path`，排除 `$user` 与 `pg_temp`。不需要逐次写入收据时，`redis_async.mark_dirty('cache', 'product', '42')` 会合并重复键，由发送者稍后读取当前状态；它不提供每次写入的独立收据，不能替代需要精确确认的 enqueue 工作流。

严格隔离仍为默认。可选的 `auto_bootstrap_cache` 在缓存键空间丢失后提供较弱保证，不应等同于严格 fence 恢复。0.0.3 明确仍为早期 beta，不适合生产。

ABI 3 移除凭据文件及旧 SQL 接口。所附 0.0.2 至 0.0.3 升级允许保留待处理和死信任务，但必须先暂停、封存、停止并移除发送者，且取得独占控制。在 PostgreSQL 停止时替换已加载库，重启后执行 `ALTER EXTENSION pg_redis_async UPDATE TO '0.0.3'`。恢复投递前，应检查投影函数固定的搜索路径及目标安全配置。

逻辑恢复保留显式无 AUTH 模式，但初始暂停且需要新隔离键。密码或 ACL 目标须重新提供凭据，使用私有 TLS 材料的目标须重新配置相应材料。检查 `stats()` 限制中的 `auth_mode`、`requires_tls_material` 和 `security_configured`。恢复配置本身不会恢复队列任务或重建 Redis 缓存。
