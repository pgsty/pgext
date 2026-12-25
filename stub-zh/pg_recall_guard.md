## 用法

来源：

- [README.md](https://github.com/Manuelreyesbravo/pg_recall_guard/blob/735d994a8c7f1c9e1160bb179baa830f9791e5bf/README.md)
- [CHANGELOG.md](https://github.com/Manuelreyesbravo/pg_recall_guard/blob/735d994a8c7f1c9e1160bb179baa830f9791e5bf/CHANGELOG.md)
- [pg_recall_guard.control](https://github.com/Manuelreyesbravo/pg_recall_guard/blob/735d994a8c7f1c9e1160bb179baa830f9791e5bf/pg_recall_guard.control)
- [pg_recall_guard--0.3.0--0.3.1.sql](https://github.com/Manuelreyesbravo/pg_recall_guard/blob/735d994a8c7f1c9e1160bb179baa830f9791e5bf/pg_recall_guard--0.3.0--0.3.1.sql)
- [pg_recall_guard--0.2.11--0.3.0.sql](https://api.pgxn.org/src/pg_recall_guard/pg_recall_guard-0.3.0/pg_recall_guard--0.2.11--0.3.0.sql)
- [README.md](https://api.pgxn.org/src/pg_recall_guard/pg_recall_guard-0.2.11/README.md)
- [pg_recall_guard.control](https://api.pgxn.org/src/pg_recall_guard/pg_recall_guard-0.2.11/pg_recall_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_recall_guard/pg_recall_guard-0.2.11/CHANGELOG.md)
- [pg_recall_guard--0.2.9--0.2.10.sql](https://api.pgxn.org/src/pg_recall_guard/pg_recall_guard-0.2.11/pg_recall_guard--0.2.9--0.2.10.sql)
- [pg_recall_guard--0.2.10--0.2.11.sql](https://api.pgxn.org/src/pg_recall_guard/pg_recall_guard-0.2.11/pg_recall_guard--0.2.10--0.2.11.sql)

`pg_recall_guard` 0.3.1 将近似最近邻结果与精确扫描比较，并保存认可的索引基线。它从 PostgreSQL 目录发现距离运算符，不再依赖 `tsm_system_rows`。

### 核心用法

```sql
CREATE EXTENSION pg_recall_guard;

SELECT index_name, table_name, access_method, operator
FROM recall_guard.vector_indexes;

SELECT recall_guard.approve(
    'items_hnsw',
    p_k => 10,
    p_sample_size => 30
);

SELECT * FROM recall_guard.check();
```

### 运行边界

`recall_guard.vector_indexes` 列出可用索引，`recall_guard.approve()` 保存测量结果与搜索设置，`recall_guard.check()` 复用这些设置，`recall_guard.measure()` 执行单次比较。等距离邻居均计为命中，因此按旧版重复向量行为批准的基线可能需要重新批准。样本来自非 NULL 向量，`k` 范围为 1–1000，`sample_size` 范围为 1–10000。部分索引、表达式索引和临时索引会被拒绝。调用者必须能读取被测表。行级安全限制见下文。每个样本执行精确计算并持有关系锁，应谨慎安排。样本不能替代真实查询流量，按名称绑定的基线也可能跨越索引替换。0.2.11 源码记录了 PostgreSQL 10–19 的测试。这是无需预加载的纯 SQL 扩展，Apache-2.0 从 0.2.3 开始适用。

### 0.2.10 的依赖与监控变化

0.2.10 不再要求 `tsm_system_rows`；`measure()` 使用 PostgreSQL 自带抽样，扩展无需 `CASCADE` 即可安装。由于 `_search_settings()` 对文档授权重新可用，监控角色可以再次执行测量。直接安装扩展即可；只有其他负载需要时才保留 `tsm_system_rows`。

### 0.2.9 的状态值变化

0.2.9 修改了 `recall_guard.check()` 返回的状态值：`degradado` 改为 `degraded`，`critico` 改为 `critical`，`NO SE PUDO MEDIR: <error>` 改为 `COULD NOT MEASURE: <error>`；`ok` 保持不变。按旧词匹配的监控过滤条件需要更新。升级脚本用英文重新定义函数和注释，不增删公开对象。

### 当前兼容性

0.2.11 更新文档及已测试的兼容性，不改变 SQL 对象。上游记录的范围为 PostgreSQL 10–19。提供的 0.2.10 至 0.2.11 SQL 升级只推进扩展版本，上述角色权限与依赖要求继续适用。

### 0.3.0 的测量限制

如果行级安全策略对调用者生效，`recall_guard.measure()` 与 `evaluate_query()` 会拒绝测量，`recall_guard.check()` 会报告 `COULD NOT MEASURE`。应使用已有权限可完整查看该表的角色。重命名索引列会保留基线。请区分测量失败与召回率偏低。

### 升级 pgvector 后复查基线

0.3.1 在 `recall_guard.check()` 结束后恢复调用者的设置。旧基线缺少迭代扫描设置时，检查会沿用早期默认值并发出警告，避免直接套用 pgvector 1.0 的新默认值。判断召回率变化前请先查看这些警告。
