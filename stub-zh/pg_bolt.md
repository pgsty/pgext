## 用法

来源：

- [pg_bolt--0.2.0--0.2.1.sql](https://github.com/craton-co/pg-bolt/blob/a3eeedcccb54d33e9c09e41e7f31f2470a8aa25d/sql/pg_bolt--0.2.0--0.2.1.sql)
- [pg_bolt--0.2.1--0.2.2.sql](https://github.com/craton-co/pg-bolt/blob/a3eeedcccb54d33e9c09e41e7f31f2470a8aa25d/sql/pg_bolt--0.2.1--0.2.2.sql)
- [ipc.rs](https://github.com/craton-co/pg-bolt/blob/a3eeedcccb54d33e9c09e41e7f31f2470a8aa25d/src/ipc.rs)

- [Generated SQL packaging](https://github.com/craton-co/pg-bolt/blob/v0.2.2/Makefile)

- [Release v0.2.2](https://github.com/craton-co/pg-bolt/releases/tag/v0.2.2)
- [SQL bindings](https://github.com/craton-co/pg-bolt/blob/v0.2.2/src/lib.rs)

- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/README.md)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/pg_bolt.control)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/sql/pg_bolt--0.2.2.sql)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/Cargo.toml)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/LICENSE)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/docs/SQL_API.md)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/docs/CONFIGURATION.md)
- [Official source](https://github.com/craton-co/pg-bolt/blob/v0.2.2/docs/MVCC_AND_CACHE.md)
- [Upgrade SQL](https://github.com/craton-co/pg-bolt/blob/v0.2.2/sql/pg_bolt--0.1.0--0.2.0.sql)

`pg_bolt` 0.2.2 在显式缓存的 Arrow 表上提供实验性 GPU 分析查询。源码通过 pgrx 0.19 声明 PostgreSQL 15–18 目标。上游 README 报告了主机及 CUDA 测试，但说明作者的 Windows 主机未执行真实 PostgreSQL pgrx 测试；兼容范围应理解为源码目标，不能视为生产环境已经验证。

### 加载与查询快照

默认后台工作进程模式需要预加载和服务器重启，请保留其他预加载项。以超级用户创建扩展；它建立不可重定位的 `bolt` 模式。GPU 执行需要 NVIDIA 驱动和 CUDA Toolkit 12 或更高版本。`cuda-stub` 用于没有 GPU 的测试。

对于已有且包含 region_id 列的表，可先禁用自动规划器卸载，仅使用显式查询：

```ini
shared_preload_libraries = 'pg_bolt'
pg_bolt.max_vram_mb = 4096
```

```sql
CREATE EXTENSION pg_bolt;
SET pg_bolt.enable_custom_scan = off;
SELECT * FROM bolt.load_table('public.sales', 'sales');
SELECT bolt.explain_tier('SELECT region_id, count(*) FROM sales GROUP BY region_id');
SELECT bolt.query_json('SELECT region_id, count(*) FROM sales GROUP BY region_id');
SELECT * FROM bolt.tables();
SELECT bolt.status();
```

`bolt.load_table` 替换指定缓存快照，`bolt.cache_table` 复用未标记脏状态的缓存，`bolt.sync_table` 刷新缓存。`bolt.evict_table` 删除缓存表；`bolt.reset_vram` 释放运行时及缓存状态。`bolt.query` 流式返回 JSONB 行，`bolt.query_json` 返回单个 JSONB 数组。`bolt.explain_sql` 展示完整 Bolt 计划。

### 配置与边界

`pg_bolt.enabled` 控制执行，`pg_bolt.enable_custom_scan` 启用规划器集成。`pg_bolt.min_offload_rows` 默认 50000。`pg_bolt.max_vram_mb` 默认为零，表示没有配置预算；正值预算使用 LRU 淘汰，并拒绝单表超过预算的情况。`pg_bolt.statement_timeout_ms` 提供协作式取消。`pg_bolt.use_bgworker` 默认开启，依赖预加载初始化的工作进程；单后端开发模式另有边界。

缓存的 Arrow 数据是快照。上游设计跟踪 DML、DDL 和事务失效，但仍将跨后端目录及快照同步列为后续工作。向应用开放前，应与普通 PostgreSQL 查询对照验证新鲜度、事务可见性、权限、RLS 和回退行为。安装 SQL 没有撤销 PUBLIC 执行权限，管理员应按角色需要审查并限制这些 SQL 入口。

扩展源码采用 Apache-2.0，而链接的 craton-bolt 依赖采用 AGPL-3.0-only；上游对组合二进制另有许可说明。CUDA-stub 测试和性能数字不能证明普遍加速或生产安全性。

### 0.2.0 版本

本版增加多列 GROUP BY 及预聚合。`bolt.sync_delta(bolt_name, delta_sql)` 仍然执行显式查询，并把结果追加到缓存表，并非自动变更数据捕获。标签现在提供匹配的 0.2.0 安装 SQL，以及空的 0.1.0 至 0.2.0 升级脚本，但没有经过核实的 0.1.1 至 0.2.0 脚本。部署前应检查已安装版本和可用升级路径，不能假设每个 0.1.x 安装都可直接迁移。

### 0.2.2 工作进程与加载修复

0.2.2 修复共享内存客户端与分块流式加载路径，仍需遵守上述快照、权限及实验性运行时边界。部署匹配的库与 SQL 文件，并重启预加载工作进程。空的 0.2.0 到 0.2.1、0.2.1 到 0.2.2 脚本提供连续升级路径，不改变 SQL 对象。

```sql
ALTER EXTENSION pg_bolt UPDATE TO '0.2.2';
```
