## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_num2int_direct_comp/pg_num2int_direct_comp-1.0.1/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_num2int_direct_comp/pg_num2int_direct_comp-1.0.1/CHANGELOG.md)
- [pg_num2int_direct_comp.control](https://api.pgxn.org/src/pg_num2int_direct_comp/pg_num2int_direct_comp-1.0.1/pg_num2int_direct_comp.control)
- [pg_num2int_direct_comp--1.0.0.sql](https://api.pgxn.org/src/pg_num2int_direct_comp/pg_num2int_direct_comp-1.0.1/pg_num2int_direct_comp--1.0.0.sql)
- [pg_num2int_direct_comp--1.0.0--1.0.1.sql](https://api.pgxn.org/src/pg_num2int_direct_comp/pg_num2int_direct_comp-1.0.1/pg_num2int_direct_comp--1.0.0--1.0.1.sql)

`pg_num2int_direct_comp` 1.0.1 为 numeric/浮点数与整数提供精确比较，并接入规划器简化及 B-tree/哈希操作符族。首个标签与 PGXN 发布日期为 2026 年 11 月 27 日。本次发布要求 PostgreSQL 16–19；早期开发快照曾声明更宽的兼容范围。

### 避免转换被索引的列

由超级用户创建这个可迁移模式的 C 扩展，无需预加载。查询搜索路径必须能找到安装模式，才能解析相应操作符。

```sql
CREATE EXTENSION pg_num2int_direct_comp;
CREATE TABLE products (id integer PRIMARY KEY, name text);
INSERT INTO products SELECT i, 'item ' || i FROM generate_series(1, 10000) AS t(i);
ANALYZE products;
EXPLAIN (COSTS OFF) SELECT * FROM products WHERE id = 42.0::numeric;
SELECT 16777217::integer = 16777216::real;
```

使用扩展的精确跨类型操作符时，最后一个表达式为假。符合条件的常量比较可以简化为整数谓词，让已有索引可用；具体执行计划仍由规划器按代价选择。

### 对象与配置

本版为 numeric、float4、float8 与 int2、int4、int8 之间的两个方向定义相等和大小比较，以及比较支持函数和 B-tree/哈希操作符族条目；不提供 numeric 与 float 之间的比较。这些操作符会改变精度边界处的比较语义，应验证代表性的过滤、连接、NULL 情形与哈希结果。

`pg_num2int_direct_comp.enable_support_functions` 默认开启，普通用户可设置。关闭它只禁止规划器简化，不会停用已安装的跨类型操作符或全部语义：

```sql
SET pg_num2int_direct_comp.enable_support_functions = off;
EXPLAIN (COSTS OFF) SELECT * FROM products WHERE 42.0::numeric = id;
SET pg_num2int_direct_comp.enable_support_functions = on;
```

### 同版本开发快照的升级

一月的开发快照也曾标为 1.0.0。十一月正式发布修复了反向比较、整数边界、浮点相等与哈希一致性、NULL 处理等错误结果问题，也修复了缺失的合并连接元数据和卸载清理。仅看扩展版本无法识别旧快照。

没有从该快照升级的 SQL 脚本；上游要求删除后重新创建扩展。应先检查依赖对象和实际源码版本，保存对象定义及数据，再安排维护窗口完成替换，不能把不受限的级联删除当作安全迁移。本次发布的清理事件触发器会在删除扩展时移除其内置操作符族条目。

### 正式 1.0.0 到 1.0.1

1.0.1 提供 `ALTER EXTENSION pg_num2int_direct_comp UPDATE TO '1.0.1'` 的直接路径；新安装使用 1.0.0 基础脚本再应用升级。它修复不同整数宽度及浮点数的合并操作符族连接，并调整 numeric 常量推导。上述一月同版本开发快照仍需单独辨认，不应假定它等于正式 1.0.0。

正式 1.0.0 实际注册的是 `pg_num2int_direct_comp.enableSupportFunctions`，文档中的 snake_case 参数在该版本只是无效的占位参数。1.0.1 改为注册 `pg_num2int_direct_comp.enable_support_functions` 并保留参数前缀，不提供旧名别名。升级前显式迁移或清除旧配置，否则旧设置会告警并被丢弃，新参数恢复默认开启。
