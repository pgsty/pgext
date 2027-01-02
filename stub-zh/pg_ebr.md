## 用法

来源：

- [README.md](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/README.md)
- [ChangeLog](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/ChangeLog)
- [extension/pg_ebr.control](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/extension/pg_ebr.control)
- [extension/Makefile](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/extension/Makefile)
- [extension/src/30_editions.sql](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/extension/src/30_editions.sql)

`pg_ebr` 让应用升级期间的不同会话使用不同版本的数据库对象。上游支持 PostgreSQL 18 和 19。安装配套动态库和 SQL，将 `pg_ebr` 加入 `shared_preload_libraries` 后重启。也可通过 `session_preload_libraries` 为所有相关会话加载。安装扩展时会创建事件触发器，需要超级用户权限。

```sql
CREATE EXTENSION pg_ebr;
SELECT ebr.current_edition();
CALL ebr.create_edition('v2');
CALL ebr.set_edition('v2');
SELECT ebr.current_edition();
```

请在测试库中执行示例。初始版本是 `ora$base`，不同版本按单链组织。迁移应用前，先验证钩子的名称解析规则，以及版本视图和跨版本触发器对并发写入的处理。
