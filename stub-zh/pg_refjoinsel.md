## 用法

来源：

- [README.md](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/README.md)
- [pg_refjoinsel.control](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/pg_refjoinsel.control)
- [pg_refjoinsel--1.0.sql](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/pg_refjoinsel--1.0.sql)
- [pg_refjoinsel.c](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/pg_refjoinsel.c)
- [LICENSE](https://github.com/danolivo/pg_refjoinsel/blob/5a149b92255c331d5826bcf44828de8fed26e3e9/LICENSE)

`pg_refjoinsel` 1.0 在规划阶段，将一列的高频值与另一张表的适用 btree 索引逐一探测，用于修正等值连接的选择率估计。它要求 PostgreSQL 18 和共享库，但不需要预加载或重启服务。

### 启用与检查

由超级用户安装扩展，并将其挂接到选定的等值运算符：

```sql
CREATE EXTENSION pg_refjoinsel;
SELECT pg_refjoinsel_attach('=(bytea,bytea)');
SELECT * FROM pg_refjoinsel_operators;
```

`pg_refjoinsel_attach(regoperator, with_restrict boolean DEFAULT false)` 通过 `ALTER OPERATOR` 修改当前数据库中的运算符。运算符必须使用标准等值估计器；若交换运算符不同，也会一并挂接。默认仅改变连接估计。启用 `with_restrict` 还会改变参数化索引扫描的估计，但会禁用该运算符的扩展统计信息，并改变 `IN` 和 `ANY` 条件的估计方式。

### 适用条件与设置

连接两侧必须恰有一侧具备高频值列表。另一侧需要适用的非部分 btree 索引；索引中位于连接列之前的列，必须由常量或完整枚举的少量连接值绑定。通过 `ANALYZE` 保持统计信息及时更新。启用 RLS 的表、安全屏障视图以及查询用户不能完整读取的列不会被探测。不满足条件的表达式回退到常规估计。

会话设置包括 `pg_refjoinsel.enable`（on）、`pg_refjoinsel.max_probes`（32）、`pg_refjoinsel.max_prefix_values`（4）、`pg_refjoinsel.tail`（containment）和 `pg_refjoinsel.trace`（off）。探测次数及前缀组合会增加规划阶段的 I/O。可选的 extrapolate 尾部模型在高频值不具代表性时可能低估结果。缓存的通用计划保留原始估计；过期统计、相关过滤条件和多列连接仍会影响准确性。

### 移除、副本与升级

移除扩展前先解除运算符挂接：

```sql
SELECT pg_refjoinsel_detach('=(bytea,bytea)');
SELECT pg_refjoinsel_detach_all();
DROP EXTENSION pg_refjoinsel;
```

仍然挂接的内置运算符会阻止扩展移除，即使使用 `CASCADE` 也一样；级联移除挂接的用户运算符则可能删除其依赖对象。运算符变更会复制到物理副本，因此物理副本和物理恢复环境必须安装相同共享库。逻辑备份与 `pg_upgrade` 不保留内置运算符的估计器变更，需要审查后重新挂接。对系统常用类型的等值运算符尤其应谨慎修改。
