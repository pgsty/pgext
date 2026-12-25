## 用法

来源：

- [README.md](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/README.md)
- [pg_refsel.control](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/pg_refsel.control)
- [pg_refsel--0.1.sql](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/pg_refsel--0.1.sql)
- [pg_refsel.c](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/pg_refsel.c)

`pg_refsel` 在 PostgreSQL 18 上估计 1C 引用列与目标表带索引的标识列之间的连接行数。它识别 `_idrref` 等命名约定，将 16 个零字节视为空引用。估算依赖列统计信息。

请在规划查询前载入库。以下示例供超级用户在专用测试库中执行。挂接估算函数会改变整个数据库的运算符定义，示例最后回滚该变更。

```sql
LOAD 'pg_refsel';
CREATE EXTENSION pg_refsel;
BEGIN;
SELECT refsel_attach('=(bytea,bytea)');
SELECT * FROM refsel_operator;
SELECT refsel_detach_all();
ROLLBACK;
```

可用 `session_preload_libraries` 为新会话载入库，或将库加入 `shared_preload_libraries` 后重启。决定保留变更前先对比代表性查询的计划。启用 `with_restrict` 可能使字节数组等值条件无法利用扩展统计信息。删除扩展前先运行 `refsel_detach_all()`，从转储恢复后需重新挂接。
