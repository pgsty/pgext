## 用法

来源：

- [README.md](https://github.com/KingresDB/Kingres/blob/kingres-0.2.1-pg19/contrib/kingres_columnar/README.md)
- [kingres_columnar.control](https://github.com/KingresDB/Kingres/blob/kingres-0.2.1-pg19/contrib/kingres_columnar/kingres_columnar.control)
- [kingres_columnar--0.2.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.2.1-pg19/contrib/kingres_columnar/kingres_columnar--0.2.sql)
- [upgrade.md](https://github.com/KingresDB/Kingres/blob/kingres-0.2.1-pg19/kingres/docs/guide/upgrade.md)
- [limitations.md](https://github.com/KingresDB/Kingres/blob/kingres-0.2.1-pg19/kingres/docs/guide/limitations.md)
- [kingres_columnar--0.1--0.2.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.2.1-pg19/contrib/kingres_columnar/kingres_columnar--0.1--0.2.sql)

`kingres_columnar` 0.2 是面向分析的追加式列存表访问方法，提供压缩条带、投影与并行扫描、最小/最大值跳过，以及包含唯一索引的 B-tree 索引。所核对的源码支持 PostgreSQL 18.7 和 19.0，无需额外内核补丁。使用这种预览存储前，应以有代表性的数据验证其行为。

### 创建并检查表

由于库会注册 WAL 资源管理器，所有写节点、备库和恢复节点都须预加载并重启。应先重启备库，再让主节点生成列存 WAL。安装需要超级用户。

```ini
shared_preload_libraries = 'kingres_columnar'
```

```sql
CREATE EXTENSION kingres_columnar;
CREATE TABLE public.events (ts timestamptz, value float8) USING columnar;
CREATE INDEX ON public.events (ts);
SELECT * FROM kingres.columnar_info('public.events');
SELECT * FROM kingres.columnar_check(false);
SELECT kingres.columnar_check_clean();
```

### 存储与运行

`columnar` 访问方法支持 `none`、`pglz`、`lz4` 和 `zstd` 压缩。`kingres.columnar_set_options` 只影响后续条带，限所有者调用且非事务性；`kingres.columnar_compact` 合并小条带，`kingres.columnar_stripes` 和 `kingres.columnar_options` 显示存储状态。读取工具要求 SELECT 权限。

本版支持 B-tree 索引、主键与唯一约束，仍不支持普通 UPDATE/DELETE、行锁、外键、非 B-tree 索引、仅索引扫描、并行索引扫描、并发创建索引或重建索引、临时表和非日志表。条带合并可能增加索引条目，完成后应执行清理。并行表扫描不代表向量化执行。

### 检查、恢复与升级

`kingres.columnar_check(false)` 检查目录、文件和头部，不验证每个存储单元。任何结果行都表示检查未完全通过，包括 `not_checked`；`kingres.columnar_check_clean()` 提供严格的布尔结果。数据库繁忙时，应查看原因，待冲突 DDL 结束后重试。修复模式、`kingres.columnar_reconcile` 和 `kingres.columnar_check_indexes` 需要超级用户权限；最后一个函数单独检查缺失的索引条目。

存在列存 WAL 后，移除库可能导致恢复失败。实验性的 WAL 资源管理器 ID 为 128。未预加载时可读取部分已有数据，但拒绝写入和转换。

从 0.1 升级到 0.2 前先安装新库。SQL 更新增加条带预留状态，不重写已有数据文件。旧格式 2 文件保持原格式直到重写；0.1 库无法读取新格式 3 文件。应先备份并遵循发布文档中的文件格式和索引前提，降级不是受支持的升级路径。
