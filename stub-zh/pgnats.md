## 用法

来源：

- [README.md](https://github.com/luxms/pgnats/blob/7606a7c2c5142a3e78cc54fe146eae5ce75e038e/README.md)
- [pgnats.control](https://github.com/luxms/pgnats/blob/7606a7c2c5142a3e78cc54fe146eae5ce75e038e/pgnats.control)
- [Cargo.toml](https://github.com/luxms/pgnats/blob/7606a7c2c5142a3e78cc54fe146eae5ce75e038e/Cargo.toml)
- [v2.2.0 release](https://github.com/luxms/pgnats/releases/tag/v2.2.0)
- [README.md](https://github.com/luxms/pgnats/blob/v2.1.0/README.md)
- [pgnats.control](https://github.com/luxms/pgnats/blob/v2.1.0/pgnats.control)
- [Cargo.toml](https://github.com/luxms/pgnats/blob/v2.1.0/Cargo.toml)
- [sql/pgnats--2.0.0--2.1.0.sql](https://github.com/luxms/pgnats/blob/v2.1.0/sql/pgnats--2.0.0--2.1.0.sql)
- [docs/security/rust-in-peace-review.md](https://github.com/luxms/pgnats/blob/v2.1.0/docs/security/rust-in-peace-review.md)

`pgnats` 2.2.0 将 PostgreSQL 连接到 NATS 发布/请求消息、JetStream、键值与对象存储。它支持 PostgreSQL 15–18；PostgreSQL 14 需要旧版。订阅与存储 API 取决于启用的构建特性。

### 启用消息功能

订阅后台工作进程需要预加载。应保留其他项，并在修改配置后重启 PostgreSQL：

```ini
shared_preload_libraries = 'pgnats.so'
```

由超级用户安装扩展并配置唯一允许的外部服务器：

```sql
CREATE EXTENSION pgnats;
CREATE SERVER nats_fdw_server
  FOREIGN DATA WRAPPER pgnats_fdw
  OPTIONS (host 'nats.example.net', port '4222', capacity '128');
SELECT nats_publish_jsonb('events.order.created', '{"id":42}'::jsonb);
SELECT nats_request_text('service.echo', 'ping', 1000);
```

扩展既非可信扩展，也不可重定位。预加载专门用于订阅工作进程；能调用简单消息函数本身不代表订阅服务已经运行。应通过消息代理端 ACL 限制 NATS 主题与凭据，并按需要配置 TLS。

### 权限与回调

2.1.0 要求以超级用户身份管理订阅和配置 FDW。订阅回调必须恰好接收一个 bytea 参数，由超级用户拥有，并位于超级用户控制的模式中。特权工作进程执行前会重新检查回调身份与所有权。升级前应复核现有回调和订阅。

普通 SQL 数据访问角色需要函数 EXECUTE 权限，以及配置的外部服务器的 USAGE 权限。管理员可向已有角色授予服务器权限：

```sql
GRANT USAGE ON FOREIGN SERVER nats_fdw_server TO application_role;
```

数据操作会检查角色变化及授权或撤权。未配置服务器时的 localhost 访问仅限超级用户。数据库权限不能替代 NATS 认证授权，消息负载仍是应用需要处理的不可信输入。

### API 与资源边界

API 包括 text、bytea 与 JSONB 发布/请求函数、JetStream 操作、键值与对象存储函数，以及构建启用时的订阅/退订支持。回调与数据类型应匹配已安装签名。PostgreSQL 回滚不会自动撤销远程副作用；应用应自行设计幂等与投递处理。

本版修复共享内存队列边界，移除依据远程对象元数据提前分配内存的行为，并在连接重新加载时清除缓存对象存储句柄。这些修复不代表消息大小无限制，也不构成完整安全保证。

### 升级到 2.1.0

安装与服务器匹配的库及 SQL 文件，然后重启 PostgreSQL，替换预加载工作进程与库。2.0.0 到 2.1.0 脚本保留 SQL 签名和对象：

```sql
ALTER EXTENSION pgnats UPDATE TO '2.1.0';
```

应保留随附构建配置中的依赖缓解措施，并在升级后验证应用角色授权、回调所有权与消息投递。更早的安装必须具备完整升级链。

### 升级至 2.2.0

2.2.0 修复了订阅死锁。订阅邮箱容量受限，过载时可能返回 SQLSTATE `53400`。通过 `pgnats.request_timeout_max_ms` 配置请求等待上限。先更新共享库，再重启并执行匹配的 SQL 更新。
