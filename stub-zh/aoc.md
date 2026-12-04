## 用法

来源：

- [aoc.control](https://github.com/mschoema/adventofcode/blob/dac6dfd66de9bcfbdd13b809bdda9fa7bac5798a/2026/aoc.control)
- [aoc--1.0.sql](https://github.com/mschoema/adventofcode/blob/dac6dfd66de9bcfbdd13b809bdda9fa7bac5798a/2026/aoc--1.0.sql)
- [aoc.c](https://github.com/mschoema/adventofcode/blob/dac6dfd66de9bcfbdd13b809bdda9fa7bac5798a/2026/aoc.c)
- [Makefile](https://github.com/mschoema/adventofcode/blob/dac6dfd66de9bcfbdd13b809bdda9fa7bac5798a/2026/Makefile)
- [day01.sql](https://github.com/mschoema/adventofcode/blob/dac6dfd66de9bcfbdd13b809bdda9fa7bac5798a/2026/days/day01.sql)

`aoc` 1.0 用于此仓库的 Advent of Code 2026 PostgreSQL 解题程序。安装 SQL 定义了 `product(bigint)` 聚合函数，C 共享库包含模块元数据。已核对的源码没有正式发布版本、明确的 PostgreSQL 主版本兼容列表或许可声明。

### 聚合用法

安装源码中的扩展文件后，由管理员启用：

```sql
CREATE EXTENSION aoc;
SELECT product(value)
FROM (VALUES (2::bigint), (3::bigint), (4::bigint)) AS input(value);
```

结果为 24。该聚合使用内置 bigint 乘法函数完成状态转换和并行合并，受 bigint 数值范围限制，可能发生溢出。它没有初始状态，因此空输入返回 NULL。

扩展支持迁移安装 schema，不需要预加载或重启。如果安装 schema 不在搜索路径中，调用 `product` 时应加上 schema 限定。

### 解题脚本

第一天的脚本创建临时输入表和频次表，然后将出现次数最多或最少的三个输入值相乘。脚本中的服务端 COPY 读取文件路径，需要相应的服务器文件读取权限。文件访问属于解题脚本，并非聚合函数本身的功能。

Makefile 的解题目标通过 DROP EXTENSION CASCADE 重建扩展，可能删除依赖扩展的对象，因此只应在可丢弃的解题数据库中运行。直接使用聚合函数无需执行这些目标。
