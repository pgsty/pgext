## 用法

来源：

- [README.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/README.md)
- [kingres_shard.control](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard.control)
- [kingres_shard--0.12.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.12.sql)
- [upgrade.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/docs/guide/upgrade.md)
- [limitations.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/docs/guide/limitations.md)
- [kingres_shard--0.8--0.9.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.8--0.9.sql)
- [Release 0.4.0](https://github.com/KingresDB/Kingres/releases/tag/kingres-0.4.0-pg19)
- [kingres_shard--0.9--0.10.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.9--0.10.sql)
- [CHANGELOG.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/CHANGELOG.md)
- [kingres_shard--0.10--0.11.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.10--0.11.sql)
- [kingres_shard--0.11--0.12.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_shard/kingres_shard--0.11--0.12.sql)

`kingres_shard` 0.12 为 KingresDB 提供哈希桶分布、参考表、分布式模式、语句路由和两阶段提交。它依赖 KingresDB 内核钩子，不能针对原版 PostgreSQL 构建。所核对的发布支持 PostgreSQL 18.7 和 19.0；发行版版本 0.4.0 与此扩展版本相互独立。

### 配置集群

每个节点都须预加载并重启。所有节点需要相同的 PostgreSQL 主版本和扩展版本、libpq 连通性及匹配的角色和数据库。准备事务容量应覆盖并发分布式工作，移动桶需要逻辑 WAL。管理 API 要求超级用户权限。

```ini
shared_preload_libraries = 'kingres_shard'
max_prepared_transactions = 100
wal_level = logical
```

```sql
CREATE EXTENSION kingres_shard;
SELECT kingres.init_cluster('host1', 5432);
SELECT kingres.add_node('host2', 5432);
CREATE TABLE public.users (id int PRIMARY KEY, name text);
SELECT kingres.create_distributed_table('public.users', 'id');
SELECT * FROM kingres.check_cluster();
```

### 路由与维护

`kingres.create_reference_table` 复制小表，`kingres.move_bucket` 和 `kingres.rebalance_plan` 管理放置位置，`kingres.recover_prepared_transactions` 处理已记录的提交决策。DDL 经由映射组主节点协调。表生命周期操作现在包括分布已有数据的表、改变分布方式和恢复普通表；执行前应检查各操作的具体限制。

扩展支持分布式模式、查询下推、重分区连接和分布式列存表。列存分布需要 `kingres_columnar` 0.2，并不支持所有在线表操作或桶拆分；参考表仍采用行存储。共享的 `kingres` 模式可与家族中的其他扩展共存。

### 升级与正确性边界

发行版 0.1.1 修复了外连接一侧包含多个分布式表时，外层 ON 等值条件错误配对桶、导致结果错误的问题。0.1.0 的默认下推路径可能触发此问题。所有服务器更新前，应使用 `SET kingres_shard.enable_pushdown = off`；仅关闭连接专用开关并不充分。为每台服务器替换匹配主版本的二进制并重启。0.1.0 到 0.1.1 的发行版更新保留 SQL 版本 0.9，无需 ALTER EXTENSION。

从更早的扩展 SQL 版本升级时，先在所有节点更新匹配的库并重启，再及时为每个节点的每个数据库应用提供的 SQL 升级链。SQL 对象落后于库时，分布式扫描和扇出写入可能失败；移动桶要求所有活跃主节点都使用当前版本。混合版本升级期间，应关闭 `kingres_shard.enable_pushdown`、`kingres_shard.enable_bulk_routing`、`kingres_shard.enable_copy_routing` 和 `kingres_shard.enable_colocated_insert_select`，待所有节点一致后恢复。早期开发版 0.5 脚本曾原地修改，依赖普通升级链前应检查文档规定的目录修复。

未启用下述协议时，两阶段提交本身不提供全局快照。不同组、甚至同一语句中的不同扫描，都可能看到不同快照；SERIALIZABLE 仅在单个节点内成立。控制平面现在实现了故障转移和切换，但自动故障转移默认关闭，同时故障及再平衡期间的故障尚缺少集群级测试。应针对实际拓扑验证恢复和可能的数据丢失。不支持跨主版本滚动升级或降级回退。

### 0.10：扩展登记与功能锁

`kingres.supported_extensions` 列出编译进库的扩展登记信息；已管理扩展的 CREATE、UPDATE、DROP 会在节点间协调，版本、库、预加载与模式信任要求必须一致。`kingres.extension_registry` 记录各库安装状态，`kingres.feature_set` 报告正在使用或被锁定的功能。不要按旧 README 中的精简列表推断当前允许集合，应查询实际登记视图。

未登记或被明确拒绝的扩展会失败。超级用户启用 `kingres_shard.allow_unlisted_extensions` 只允许未登记扩展在当前节点作为 unmanaged 安装，不能绕过明确拒绝或使其自动具备分布式支持。被锁定的分片、移动、分区等操作会被拒绝，相关类 `KE` 错误需要修改配置或状态，不能靠原样重试解决。

0.2.0 发行版同时扩展重分区连接及分片组上的 UPDATE FROM、DELETE USING。安装新库后在所有节点应用 0.9 到 0.10 SQL 升级；混合版本期间关闭 `kingres_shard.enable_repartition_join` 与 `kingres_shard.enable_write_from`，并遵循既有路由开关和停流要求。两阶段提交仍不提供跨组原子快照。

### 发行版 0.2.1

SQL 版本仍为 0.10。本版修复复制备库期间丢失已变更预加载列表的问题，并重新捆绑 pg_cron。启用该调度器前须升级所有服务器；受管配置、目标数据库及所需重启顺序由扩展登记机制检查。某个库的配置仍被保存时，不能移除该库。这些变化不解除既有混合版本与全局快照限制。

### 0.12：原子可见性

发行版 0.4.0 将此扩展经 SQL 0.11 升级至 0.12。0.11 增加了 `kingres.lock_table_everywhere` 与 `kingres.copy_table_cut`，用于协调维护和分布式表快照。安装匹配的内核与共享库后，应在每个节点应用提供的 SQL 升级链。

0.12 增加了需主动启用的 `kingres_shard.atomic_visibility`，包含 `off`、`record`、`observe` 和 `enforce` 模式，通过 `kingres.av_set_mode` 控制，默认仍为关闭。记录模式提供事务成员证据；观察模式测量违规情况，但不强制改变读取结果。强制模式为覆盖范围内跨组、顶层、只读的 `READ COMMITTED` SELECT 语句验证快照。游标、函数、重分区连接以及已经执行写入的事务均有特定限制；这不是通用的全局可串行化快照。

启用强制模式前，应审阅完整协议设置并确认所有节点就绪。证据缺失、超时或严格模式下未覆盖的语句，可能分别以 `KS024`、`KS023` 或 `KS025` 失败。新模式不消除既有的混合版本、恢复与降级限制。
