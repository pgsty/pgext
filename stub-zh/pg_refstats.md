## 用法

来源：

- [README.md](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/README.md)
- [pg_refstats.control](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/pg_refstats.control)
- [pg_refstats--1.0.sql](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/pg_refstats--1.0.sql)
- [pg_refstats.c](https://github.com/danolivo/pg_refstats/blob/9e37c40fa14eeced180c580a5dfe3bfcb648ccc9/pg_refstats.c)

`pg_refstats` 为 1C:Enterprise 成对引用列创建扩展统计信息。它在永久表和临时表中识别名称以 TRef、RRef 结尾且前缀匹配的 bytea 列，兼容大小写和下划线变体。核对的源码提供 SQL 版本 1.0，文档支持 PostgreSQL 16–18。

### 启用与补建统计

在共享或会话预加载设置中加入 `pg_refstats`，保留已有库。共享预加载需要重启服务器；会话预加载在新连接中生效。钩子可以在未安装 SQL 扩展时工作；创建扩展会增加管理函数，并使永久表上的自动统计对象归属于扩展。

```sql
CREATE EXTENSION pg_refstats;
CREATE TABLE reference_demo (
  id bigint, object_tref bytea, object_rref bytea
);
SELECT * FROM pg_refstats_pairs('reference_demo');
SELECT pg_refstats_build('reference_demo');
ANALYZE reference_demo;
SELECT statname, columns, kinds FROM pg_refstats_objects;
```

新表和新增完整列对会在定义命令结束后自动处理。已有表可用 `pg_refstats_build_all()` 补建。统计信息要经过 ANALYZE 才能发挥作用；本模块不会持续分析表。

### 配置与边界

`pg_refstats.enable`、`pg_refstats.permanent_tables` 和 `pg_refstats.temp_tables` 默认开启。`pg_refstats.kinds` 默认为 dependencies 与 ndistinct，不接受 MCV。`pg_refstats_remove()` 删除永久表上带有模块标记的统计对象。

安装需要超级用户。手动创建要求拥有目标表，自动操作也以表所有者身份执行。自动失败转为警告，手动调用则正常报错。已有统计对象若恰好覆盖同一列对，会被跳过。临时对象属于会话，不附属于扩展；Tantor 的内存临时目录启用时，此临时表路径会停用。

这些统计信息改善限制条件与分组的估算，不改善连接选择率。创建统计会增加 DDL 和 ANALYZE 工作量。应在真实负载上检查计划，不能假定所有引用查询都会改善。
