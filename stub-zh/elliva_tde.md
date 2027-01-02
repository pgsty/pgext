## 用法

来源：

- [README.md](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/README.md)
- [elliva_tde.control](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/elliva_tde.control)
- [docs/runbook.md](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/docs/runbook.md)
- [elliva_tde--0.9.sql](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/elliva_tde--0.9.sql)

`elliva_tde` 提供加密表存储与加密列类型。0.9 是适用于 PostgreSQL 16–18 的预览版。安装匹配服务端版本的文件，将 `elliva_tde` 加入 `shared_preload_libraries` 后重启。以超级用户在可丢弃的测试库中检查安装情况。

```sql
CREATE EXTENSION elliva_tde;
SELECT public.elliva_tde_version();
```

创建扩展不会改变已有数据表。使用 `elliva_heap` 前，按上游运维指南配置密钥提供程序和数据库密钥。核对当前服务器版本的限制，并使用实际密钥服务演练备份与恢复。失去密钥访问权限可能导致存储的数据无法读取。
