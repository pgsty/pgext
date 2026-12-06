## 用法

来源：

- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/LICENSE)
- [pg_js.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_js/pg_js.control)
- [pg_js--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_js/pg_js--1.0.sql)
- [pg_js.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_js/pg_js.c)
- [meson.build](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_js/meson.build)

`pg_js` 1.0 为基于 PostgreSQL 18 的 AlohaDB 21.10.0 增加 JavaScript 过程语言 `js`。这是面向该发行版的预览模块，尚未证实可直接用于原版 PostgreSQL。

### 启用与执行

扩展安装需要超级用户。语言本身受信任，拥有其 USAGE 权限的角色可以创建函数。普通 SQL 调用无需预加载或重启。

```sql
CREATE EXTENSION pg_js;
CREATE FUNCTION js_add(a int, b int) RETURNS int
LANGUAGE js AS $$ return a + b; $$;
SELECT js_add(2, 3);
DO $$ console.log('JavaScript in PostgreSQL'); $$ LANGUAGE js;
```

函数体可以使用异步 JavaScript，或使用 ES 模块的默认导出。集合返回函数应返回可迭代对象。触发器可访问 `NEW`、`OLD` 和 `TG`。Promise、计时器和微任务会在 SQL 调用返回前完成，不支持加载外部模块。

### SQL、密钥与 HTTP

`db.query(text, params)` 和带标签的 SQL 模板按调用者权限与 RLS 执行参数化 SQL。每条语句使用子事务，SQL 错误转为可捕获异常。STABLE 函数不能写入。数值转为 JavaScript 数字时可能损失精度，需要精确数值输出时应返回字符串。

`env.get(name)` 按函数所有者的权限读取 `pg_js_env`。管理接口为 `pg_js_env_set`、`pg_js_env_set_vault` 和 `pg_js_env_unset`；表与修改函数均撤销公众访问权限。使用保险库选项需要另行提供相应设施。

`fetch()` 依赖 libcurl，默认关闭，须由超级用户配置 `pg_js.fetch_allowed_hosts` 后才能使用，重定向也会检查允许列表。`pg_js.fetch_timeout` 默认 10 秒，`pg_js.fetch_max_bytes` 默认 10 MB；响应体会缓冲，底层请求顺序执行。通过 HTTP 对外提供函数还需单独配置 REST API。

### 资源与隔离边界

每个函数和调用角色在后端中有各自缓存的上下文。共享同一角色的不同应用用户可能沿用模块全局变量，不应在其中保存用户专属密钥；`pg_js.context_reuse = off` 会为每次调用创建新上下文。

`pg_js.max_contexts` 默认为每个后端 32 个上下文，`pg_js.memory_limit` 默认为每个上下文 64 MB，`pg_js.time_limit` 默认为 10 秒，并受 `pg_js.max_time_limit` 限制。取消查询和语句超时也会中断脚本。

```sql
SELECT pg_js_engine_version();
SELECT * FROM pg_js_contexts();
SELECT pg_js_reset();
```

重置只影响当前后端缓存的上下文。维护时保持扩展二进制与 SQL 匹配，安全备份密钥表，并对依赖引擎行为的函数预演升级。
