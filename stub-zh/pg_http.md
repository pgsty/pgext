## 用法

来源：

- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/LICENSE)
- [pg_http.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_http/pg_http.control)
- [pg_http--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_http/pg_http--1.0.sql)
- [pg_http.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_http/pg_http.c)
- [http_client.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_http/http_client.c)

`pg_http` 1.0 是 AlohaDB 的同步 HTTP 客户端，与 pgsql-http 项目中以 `pg_http` 为包名发行的 `http` 扩展不同，两者在 public 模式中的同名函数可能冲突。

这些是 AlohaDB 21.2.0（PostgreSQL 18 分支）的预览模块，尚未确认与原版 PostgreSQL 的兼容性。

### 启用与调用

由超级用户将扩展安装到固定的 `public` 模式。请求默认禁用，需要显式开启仅超级用户可设置的 `pg_http.enabled`。无需预加载或重启。

```sql
CREATE EXTENSION pg_http;
SET pg_http.enabled = on;
SELECT status, response_headers, body
FROM http_get('http://127.0.0.1:8080/health', timeout_ms => 1000);
```

`http_get`、`http_post`、`http_put`、`http_delete` 和 `http_request` 返回状态、JSONB 响应头和文本正文。默认超时 30000 毫秒，受 `pg_http.max_timeout_ms` 限制，管理员可将上限设为 1000–300000 毫秒。调用会阻塞后端直到完成或报错。

### 网络边界

所审阅的原始套接字客户端只支持明文 HTTP，并明确拒绝 HTTPS，尽管顶层 README 使用了 HTTPS 示例。未发现经过验证的 URL 或目标地址白名单。应限制 SQL EXECUTE 授权与网络出口，只访问可信目标，避免在明文请求中携带秘密。外部副作用不会随 SQL 事务回滚，不能将触发器调用视为事务性投递。

该模块原名为 `alohadb_http`。应使用匹配的 AlohaDB 文件及转换流程，不能将其作为 pgsql-http 的直接替代。
