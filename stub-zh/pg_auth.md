## 用法

来源：

- [pg_auth--1.1--1.2.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_auth/pg_auth--1.1--1.2.sql)
- [pg_auth--1.2--1.3.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_auth/pg_auth--1.2--1.3.sql)

- [pg_auth upgrade SQL](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/contrib/pg_auth/pg_auth--1.0--1.1.sql)



- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/LICENSE)
- [contrib/pg_auth/pg_auth.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/contrib/pg_auth/pg_auth.control)
- [contrib/pg_auth/pg_auth--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/contrib/pg_auth/pg_auth--1.0.sql)
- [contrib/pg_auth/pg_auth.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/contrib/pg_auth/pg_auth.c)
- [contrib/pg_auth/meson.build](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.10.0/contrib/pg_auth/meson.build)

`pg_auth` 1.3 是 AlohaDB 的预览身份认证扩展，为 `pg_restapi` 的 `/auth/v1` API 提供支持，在固定的 `auth` 模式中保存用户、身份、会话、轮换刷新令牌、MFA 与提供者配置。所审阅发行版为基于 PostgreSQL 18 的 AlohaDB 21.10.0，并不表示可直接用于原版 PostgreSQL。

### 启用认证

SQL 安装要求 `pgcrypto`、PL/pgSQL 以及 1.3 或更新版本的 `pg_restapi`。安装匹配的 AlohaDB 库、启用 REST 监听器，并为 `pg_restapi.jwt_secret` 配置至少 32 个字符的高强度随机值。预加载 `pg_auth` 会启动可选邮件进程，也可另行调度 `auth.process_outbox()`；预加载变更需要重启。

```ini
shared_preload_libraries = 'pg_restapi, pg_auth'
pg_restapi.database = 'appdb'
pg_auth.database = 'appdb'
```

```sql
CREATE EXTENSION pg_auth CASCADE;
SELECT auth.configure('site_url', 'https://app.example.com');
SELECT auth.configure('uri_allow_list', 'https://app.example.com/**');
SELECT auth.configure('api_external_url', 'https://db.example.com');
SELECT auth.sign_api_key('anon');
SELECT * FROM auth.settings();
```

管理 SQL 需由具备相应权限的角色执行。安装会创建缺失的 `anon`、`authenticated`、`service_role`、`auth_admin` 无登录角色，其中 `service_role` 拥有 BYPASSRLS。若这些名称已属于超级用户角色，安装将被阻止。服务角色密钥只能保存在服务端，发送凭据前应为监听器配置 HTTPS 前端。

### API 与 SQL 对象

可用兼容的 Supabase 客户端注册、密码登录、刷新与退出。`auth.uid()`、`auth.role()`、`auth.email()`、`auth.jwt()` 将已验证请求的声明提供给 SQL 策略，但自身不能认证任意 SQL 会话。`auth.configure` 管理配置，`auth.set_provider` 配置 OAuth 提供者，`auth.email_outbox` 保存待发送邮件。

SMTP 与 OAuth 授权码交换要求 libcurl。WebAuthn MFA 需要匹配的 OpenSSL 构建，SAML 还要求 libxml2；不支持的构建会明确报错。此处 WebAuthn 是第二因素，而非通行密钥登录。仍不支持 Web3 和恢复码。1.1 新增经显式配置的 OpenID Connect ID 令牌登录，见下文。

### 权限与恢复

安装会撤销公众对认证表及内部函数的权限，仅公开声明辅助函数。HTTP 认证工作以 `auth_admin` 执行，配置与密钥签名函数另有限制。`auth.settings()` 隐藏显示密钥并不等于加密存储提供者、TOTP 或 SMTP 密钥。应保护数据库备份、重定向、邮件短信端点及代理信任配置。不要通过删除扩展进行升级：账号和会话数据属于扩展，而集群角色会在删除后保留。

### 1.1 ID 令牌与升级

ID 令牌授权校验提供者的 RS256/ES256 签名密钥、签发者、受众、过期时间与 nonce。通过 `auth.set_provider` 及 `auth.providers` 配置 `jwks_url` 和允许的 `id_token_audiences`；除非经过审查的客户端流程明确要求，否则保持 `id_token_skip_nonce` 为 false。提供者发现不代表信任任意令牌签发者；获取密钥需要 libcurl。

密钥缓存一小时，遇到未知密钥 ID 时刷新，两次获取至少间隔 30 秒。获取失败会保留已有缓存密钥，撤销与轮换流程须考虑这一点。外部令牌用于登录并建立本地会话，本地会话和 API 密钥仍使用 HS256。

安装匹配二进制并重启预加载进程，先将 `pg_restapi` 升级至 1.3，再执行 `ALTER EXTENSION pg_auth UPDATE TO '1.3'`。升级保留账号数据，但改变提供者 API；启用新授权方式前须验证依赖调用及备份恢复。

### 1.2–1.3 安全与限流

1.2 迁移修复手机号预注册处理，对每个因素限制错误 TOTP 尝试，使用可信代理追加的最右侧转发地址，并将重定向通配符限制在配置的主机内。只有在代理能控制转发头时才信任这些头。1.3 按后端拆分限流计数，避免密码哈希期间请求串行等待。其他进程尚未提交的命中不可见，因此并发突发可能超过名义限制。应安装完整 SQL 升级链，并保留账号与会话数据。
