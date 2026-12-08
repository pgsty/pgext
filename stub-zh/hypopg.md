## 用法

来源：

- [hypopg--1.4.5--1.4.6.sql](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/hypopg--1.4.5--1.4.6.sql)
- [HypoPG SQL](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/hypopg--1.4.6.sql)
- [README.md](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/README.md)
- [hypopg.control](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/hypopg.control)
- [CHANGELOG.md](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/CHANGELOG.md)


HypoPG 允许创建仅存在于当前会话中的假想（虚拟）索引，这些索引可被 `EXPLAIN`（不带 `ANALYZE`）在查询规划时考虑。这使得无需实际创建索引即可测试索引对查询的影响。

### 函数

| 函数 | 描述 |
|------|------|
| `hypopg_create_index(query text)` | 使用 CREATE INDEX 语法创建假想索引 |
| `hypopg_list_indexes` | 列出当前会话中的所有假想索引 |
| `hypopg_drop_index(oid)` | 通过 OID 删除特定假想索引 |
| `hypopg_reset()` | 删除所有假想索引 |
| `hypopg()` | 以类似 pg_index 的格式返回假想索引 |

### 工作流程

创建测试表并查看基线执行计划：

```sql
CREATE EXTENSION hypopg;
CREATE TABLE hypo AS SELECT id, 'line ' || id AS val FROM generate_series(1, 10000) id;
ANALYZE hypo;
EXPLAIN SELECT * FROM hypo WHERE id = 1;
-- Seq Scan on hypo (cost=0.00..170.00 rows=1 width=15)
```

创建假想索引：

```sql
SELECT * FROM hypopg_create_index('CREATE INDEX ON hypo (id)');
--  indexrelid |      indexname
-- ------------+----------------------
--       13543 | <13543>btree_hypo_id
```

查看使用假想索引后的执行计划：

```sql
EXPLAIN SELECT * FROM hypo WHERE id = 1;
-- Index Scan using <13543>btree_hypo_id on hypo (cost=0.04..8.06 rows=1 width=15)
```

列出和管理假想索引：

```sql
SELECT * FROM hypopg_list_indexes;
SELECT * FROM hypopg_drop_index(13543);
SELECT * FROM hypopg_reset();
```

### 限制

- 只有不带 `ANALYZE` 的 `EXPLAIN` 才会考虑假想索引
- 假想索引仅存在于当前后端会话中
- 其他并发连接不受影响
- 索引名称和部分 CREATE INDEX 选项会被忽略


### 1.4.4 与升级边界

上游 1.4.4 修复大 OID 下的假想索引名称、依赖对象失效、INCLUDE 列数量限制和 EXPLAIN 失败后的状态，并补充 PostgreSQL 19 兼容性修复。假想索引仍仅存在于单个后端，只影响不带 ANALYZE 的 EXPLAIN。请根据已安装版本使用对应的 SQL 升级路径。重连或重置后端可清除假想状态；上游发布不代表对应软件包已经提供。

### 1.4.5 修复

HypoPG 1.4.5 修复假想索引估算和涉及关系标识符的崩溃。发行包提供从 1.4.4 升级的 SQL 路径。假想状态与 EXPLAIN 测试应留在同一后端，不使用 ANALYZE。

### 升级到 1.4.6

使用 1.4.6 时，`DISCARD ALL` 也会清除当前会话的假想索引。本版修正了大小估算和访问检查。安装匹配的库与 SQL，重新连接仍使用旧库的会话，再从 1.4.5 执行 `ALTER EXTENSION hypopg UPDATE TO '1.4.6'`。使用该路径前应核对软件包版本。
