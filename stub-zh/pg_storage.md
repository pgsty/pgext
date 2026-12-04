## 用法

来源：

- [pg_storage upgrade SQL](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_storage/pg_storage--1.0--1.1.sql)



- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/README.md)
- [contrib/pg_storage/pg_storage.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_storage/pg_storage.control)
- [contrib/pg_storage/pg_storage--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_storage/pg_storage--1.0.sql)
- [contrib/pg_storage/Makefile](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_storage/Makefile)
- [contrib/pg_restapi/pg_restapi.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_restapi/pg_restapi.c)

`pg_storage` 1.1 为 AlohaDB 的 `pg_restapi` `/storage/v1` API 提供固定 `storage` 模式、对象元数据及策略辅助函数。所审阅 AlohaDB 21.7.0 发行版基于 PostgreSQL 18。扩展不安装独立库，但 `storage.gc()` 调用 `pg_restapi` C 库：虽然 control 未列出 `requires`，仍然需要匹配的 REST 二进制。

### 安装并定义访问

超级用户先安装匹配的 `pg_restapi` 扩展并启用监听器，再创建 `pg_storage`。预加载和重启用于 REST 进程，并不存在单独的存储进程。若需要自动表授权，应在安装前创建 API 角色；可选的 `pg_auth` 提供常用角色与声明辅助函数。

```sql
CREATE EXTENSION pg_restapi;
CREATE EXTENSION pg_storage;
INSERT INTO storage.buckets (id, name, public) VALUES ('documents', 'documents', false);
SELECT storage.foldername('team/report.pdf'), storage.filename('team/report.pdf'),
       storage.extension('team/report.pdf');
```

示例创建私有桶，但不添加对象策略。`storage.buckets` 与 `storage.objects` 启用行级安全；使用 API 前，应为目标角色编写策略并授予表权限。上传需要 INSERT，覆盖还需 SELECT/UPDATE，下载和列表需要 SELECT，删除需要 SELECT/DELETE。拥有 BYPASSRLS 的 `service_role` 会绕过策略。扩展本身不提供 `auth.uid()`，策略也可使用已验证的 `request.jwt.claim.sub`。

### 数据与维护

`storage.list_objects` 与 `storage.list_objects_v2` 在调用者策略下列出对象名称。元数据保存在 `storage.objects`，字节内容由 REST 后端配置决定，可存入文件、`storage.object_blobs` 或 S3。可续传上传使用仅供服务器访问的记账表。元数据与负载存储必须能够一并恢复，普通数据库转储不包含文件系统或 S3 中的内容。

`storage.gc(min_age)` 删除符合条件的未引用内容与废弃上传，不允许公众执行；REST 进程也会定期维护。不要直接删除元数据来替代 API 协调的生命周期操作。删除扩展前应保存数据。

### API 边界

实现会检查对象名称、MIME 类型与文件大小。配置 `pg_restapi.storage_max_file_size` 时必须考虑工作进程内存：完整 HTTP 请求与响应会被缓冲，因此大对象应使用受限大小的续传分块与 Range 下载。签名 URL 依赖 JWT 密钥，轮换密钥会使其失效。尚未实现完整 S3 协议服务、对象版本管理、生命周期规则和多范围下载。这仍是 AlohaDB 预览能力，并非已验证的原版 PostgreSQL 存储服务。

### 1.1 升级

安装匹配的 AlohaDB 文件，再通过所附 1.0 至 1.1 脚本执行 `ALTER EXTENSION pg_storage UPDATE TO '1.1'`。该 SQL 升级仅修改表描述，不增加存储能力，也不改变授权、策略及负载备份要求。原生 REST 变更须使用匹配二进制，并按 REST 进程的正常流程重启。
