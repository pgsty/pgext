## 用法

来源：

- [packages/pg18-shim/README.md](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/packages/pg18-shim/README.md)
- [packages/pg18-shim/pgpm-pg18-shim.control](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/packages/pg18-shim/pgpm-pg18-shim.control)
- [packages/pg18-shim/sql/pgpm-pg18-shim--0.47.15.sql](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/packages/pg18-shim/sql/pgpm-pg18-shim--0.47.15.sql)
- [packages/pg18-shim/Makefile](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/packages/pg18-shim/Makefile)
- [packages/pg18-shim/revert/functions/uuidv7.sql](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/packages/pg18-shim/revert/functions/uuidv7.sql)
- [.github/workflows/ci.yml](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/.github/workflows/ci.yml)
- [LICENSE](https://github.com/constructive-io/pgpm-modules/blob/2d039957d3f34d71fd579838e0f11467e43766c5/LICENSE)

`pgpm-pg18-shim` 0.47.15 提供按需启用的 SQL UUIDv7 兼容实现，应在依赖 `uuidv7()` 列默认值的模块之前启用。在 PostgreSQL 18 上会保留原生函数；仅当服务器上没有合适的已有函数时，才创建 `public.uuidv7()`。

### 启用

```sql
CREATE EXTENSION "pgpm-pg18-shim";
SELECT uuidv7();
```

扩展依赖 `plpgsql`，不可迁移模式，不含共享库，也不需要预加载。control 文件设置了 `superuser=false`，但安装角色仍须有权创建扩展，并在需要时于 `public` 中创建函数。上游 CI 明确使用 PostgreSQL 18；README 提及旧版本服务器的使用场景，但没有给出支持的最低主版本。

### 函数与兼容边界

安装过程会在 `pg_catalog` 和 `public` 中检查名为 `uuidv7`、无需提供实参即可调用的函数，包括所有参数都有默认值的函数。如果找到，就保持原函数不变。否则，兼容实现会组合 Unix 毫秒时间戳、随机 UUID 位以及 RFC 9562 的版本和变体布局。创建的函数属于 volatile，返回 `uuid`，并向 PUBLIC 授予执行权限。

兼容实现不接受可选的时间偏移参数，也不保证同一毫秒内的顺序。生成的标识符不应替代访问令牌。若兼容函数安装在 `public` 中，应将该模式放入预期搜索路径，或显式调用 `public.uuidv7()`；PostgreSQL 18 原生函数位于 `pg_catalog`。

### 移除

移除扩展会影响其创建的对象；安装时跳过的已有函数不会被纳入扩展。上游另行提供的迁移回退脚本也会先检查所属标记，再删除兼容函数。移除前应检查依赖该函数的列默认值，并避免级联删除应用对象。
