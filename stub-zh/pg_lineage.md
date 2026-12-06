## 用法

来源：

- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/LICENSE)
- [pg_lineage.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_lineage/pg_lineage.control)
- [pg_lineage--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_lineage/pg_lineage--1.0.sql)
- [Makefile](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_lineage/Makefile)
- [lineage.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_lineage/sql/lineage.sql)

`pg_lineage` 1.0 记录可重现的数据集指纹，将模型版本关联到数据集，并在系统版本表上提供可写的覆盖式分支。

这些是 AlohaDB 21.2.0（PostgreSQL 18 分支）的预览模块，尚未确认与原版 PostgreSQL 的兼容性。

### 快照与检查

由超级用户安装 SQL/PLpgSQL 扩展。源表必须已经由匹配的 AlohaDB `pg_temporal` 或 `pg_bitemporal` 实现启用版本管理，其他项目的同名扩展不能替代。`pg_lineage` 自身不要求预加载。

```sql
CREATE EXTENSION pg_lineage;
SELECT * FROM lineage_snapshot('train_v3', ARRAY['customers'::regclass], 'training dataset');
SELECT lineage_link_model('churn', 'v3', 'train_v3', '{"auc":0.91}'::jsonb);
SELECT * FROM lineage_verify('train_v3');
SELECT * FROM lineage_read_snapshot(NULL::customers, 'train_v3');
```

示例假定已存在启用版本管理的 `customers` 表。快照只保存时间戳、行数和内容哈希，不复制或固定历史行。重现数据要求保留时态历史及相关模式；`lineage_verify` 可检测历史数据变化或缺失，但不会修复。

### 分支与维护

`lineage_branch_create` 使用真实主键，在分支时点的基础数据上创建视图、增量表和删除标记。对视图的写入修改覆盖层。`lineage_branch_diff` 比较分支与基础数据，`lineage_branch_merge` 经冲突检查后写回变更；`force=true` 会绕过冲突拒绝，需要单独审查。

操作使用调用者权限，需要访问基础表、历史表及模式对象。分支不提供数据库或租户隔离。通过 `lineage_branch_drop` 删除分支、通过 `lineage_snapshot_drop` 删除快照元数据，同时独立保留被引用的历史和真正的备份。该模块原名为 `alohadb_lineage`。
