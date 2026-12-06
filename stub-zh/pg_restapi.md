## 用法

来源：

- [restapi_jwks.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/restapi_jwks.c)


- [pg_restapi upgrade SQL](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi--1.2--1.3.sql)



- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/LICENSE)
- [pg_restapi.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi.control)
- [pg_restapi--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi--1.0.sql)
- [pg_restapi--1.0--1.1.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi--1.0--1.1.sql)
- [pg_restapi--1.1--1.2.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi--1.1--1.2.sql)
- [pg_restapi.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi.c)
- [restapi_http.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/restapi_http.c)
- [restapi_otlp.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/restapi_otlp.c)

`pg_restapi` 1.3 在 AlohaDB 21.7.0（PostgreSQL 18 分支）中提供 SQL CRUD 处理器及可选 HTTP/OTLP 服务器，也提供兼容 PostgREST 的路由，以及可选认证和对象存储模块的网络入口。尚未确认与原版 PostgreSQL 的兼容性。

### SQL 与网络启用

```sql
CREATE EXTENSION pg_restapi;
SELECT * FROM pg_restapi_endpoints();
SELECT * FROM pg_restapi_status();
```

由超级用户安装 SQL 对象。启用工作进程时，保留已有预加载项并加入 `pg_restapi`，配置目标数据库、模式及专用的非超级用户默认角色，限制监听地址，然后重启。直接 SQL 处理器独立于该监听器。

默认监听所有 IPv4 地址。发送凭据前，应通过 `pg_restapi.ssl`、证书与密钥设置启用原生 TLS，或使用可信 TLS 代理。TLS 设置可重载；证书重载失败会保留原有可用配置，因此须检查日志并验证端点。

### 认证与角色边界

表 API 拒绝超级用户角色，并要求配置 `pg_restapi.default_role`。旧的 `X-PG-Role` 覆盖受 `pg_restapi.allowed_roles` 限制，空列表不允许任意切换角色。`pg_restapi.api_token` 可保护旧 `/api/` 端点，共享 token 并不等于独立用户认证。

HS256 JWT 路由要求为 `pg_restapi.jwt_secret` 设置至少 32 个字符的高强度随机值，并收紧 `pg_restapi.jwt_roles` 白名单。HS256 角色声明只能选择允许的非超级用户角色；实现校验过期与生效时间，并可校验受众。Authorization Bearer 优先于 `apikey`。服务角色密钥可能绕过 RLS，必须保护，且只授予必要的表、模式和函数权限。

### 路由与可选模块

`/rest/v1` 提供文档列出的 PostgREST 子集，在事务内应用角色、权限与 RLS。RPC 和函数模式需要显式配置。`pg_auth` 提供 `/auth/v1`，`pg_storage` 为 `/storage/v1` 提供元数据，二者均须另外安装配置。Realtime WebSocket 数据库变更投递还要求逻辑 WAL。兼容性声明不代表覆盖所有 Supabase 服务或客户端能力。

### OTLP 与升级

`/v1/traces` 现在接受 OTLP/HTTP protobuf 或 JSON，并可使用 gzip 压缩。可选的 `pg_restapi.otlp_grpc_port` 在 HTTP/2 上增加 TraceService Export 端点，修改端口需重启。两种协议均使用 `pg_restapi.otlp_token`、解压后载荷限制，并以非超级用户默认角色调用同一 JSONB 摄取函数，忽略 `X-PG-Role`。配置 `pg_restapi.otlp_traces_function`，例如 `agenttrace.agenttrace_ingest_otlp`，并显式授权写入者。函数配置为空会禁用摄取，错误会回滚该请求。

SQL 扩展版本现为 1.3，与发行版 21.7.0 独立。安装匹配的 AlohaDB 文件、重启预加载进程，再通过 `ALTER EXTENSION pg_restapi UPDATE TO '1.3'` 使用提供的 1.0 至 1.1 至 1.2 至 1.3 SQL 链。开放新路由前应审查密钥、角色白名单、RLS、端点限制和已验证的备份。旧名称 `alohadb_restapi` 需另行遵循转换流程。

### 1.3 公钥与持久 HTTP

RS256/ES256 JWT 使用 `pg_restapi.jwt_jwks` 配置的 HTTPS URL 或本地密钥文件，要求明确的 `pg_restapi.jwt_issuers` 白名单，并应用受众及角色限制。应收紧接受的签发者范围；获取失败保留旧密钥会影响撤销生效时间。验证签名本身不能代替请求授权。

`pg_restapi_jwt_verify_jwks(token,jwks)` 仅验证签名及 exp/nbf，调用者还须独立检查签发者、受众及其他必需声明。HTTP 验证器另外应用已配置的签发者、受众和角色策略。

HTTP/1.1 keepalive 默认空闲超时 15 秒、最多 1000 个请求，设置可重载，超时为 0 时禁用。过去读取至连接关闭的客户端须改为读取 Content-Length，或发送 Connection: close。
