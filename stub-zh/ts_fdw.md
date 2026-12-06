## 用法

来源：

- [README.md](https://github.com/dbis-ilm/timeseries/blob/b56bd11f5266a48223d5f276e334f53947fdc808/README.md)
- [pg/README.md](https://github.com/dbis-ilm/timeseries/blob/b56bd11f5266a48223d5f276e334f53947fdc808/pg/README.md)
- [pg/ts_fdw.control](https://github.com/dbis-ilm/timeseries/blob/b56bd11f5266a48223d5f276e334f53947fdc808/pg/ts_fdw.control)
- [pg/ts_fdw--0.0.2.sql](https://github.com/dbis-ilm/timeseries/blob/b56bd11f5266a48223d5f276e334f53947fdc808/pg/ts_fdw--0.0.2.sql)
- [pg/ts_fdw.c](https://github.com/dbis-ilm/timeseries/blob/b56bd11f5266a48223d5f276e334f53947fdc808/pg/ts_fdw.c)
- [src/ts_c_api.cpp](https://github.com/dbis-ilm/timeseries/blob/b56bd11f5266a48223d5f276e334f53947fdc808/src/ts_c_api.cpp)

`ts_fdw` 0.0.2 通过 PostgreSQL 外表访问仅追加的 C++ 时序存储。文档给出的构建目标是 PostgreSQL 18。这是实验性的源码扩展：插入不能回滚，每张表最多只能有一个写入后端。

### 创建并查询外表

先安装 FDW 及其 `libts_storage` 库，再由超级用户创建扩展；此操作会安装 FDW 和事件触发器。控制文件允许重定位，不要求共享预加载。应按应用需要授予服务器和外表权限。

```sql
CREATE EXTENSION ts_fdw;
CREATE SERVER ts_server FOREIGN DATA WRAPPER ts_fdw OPTIONS (sync 'auto');
CREATE FOREIGN TABLE readings (
    tstamp timestamp NOT NULL,
    sensor_id integer NOT NULL,
    value double precision NOT NULL
) SERVER ts_server;
INSERT INTO readings VALUES (TIMESTAMP '2026-12-01 00:00:00', 1, 21.5);
SELECT * FROM readings
 WHERE tstamp >= TIMESTAMP '2026-12-01 00:00:00';
```

表中必须包含不带时区的时间戳列。第一个此类列用于时间范围裁剪与排序；示例按上游用法指南将其命名为 `tstamp`。支持的标量列为整数、双精度浮点、时间戳、text、varchar 和 char。应使用非空输入，插入桥接层不向存储引擎传递独立的空值位图。不支持 UPDATE 和 DELETE。

### 持久化与可见性

`sync` 可配置在服务器或外表上，外表设置优先。`auto` 在提交时写入插入行并执行 fsync；正整数如 `60` 将同步频率限制为每个间隔一次，由后续提交触发；`off` 禁用提交时同步。两种延迟模式在崩溃后都可能丢失已提交行。这些策略不提供事务回滚或多写入者协调。

其他后端只有在新行已经写入且读取端重新打开文件后才能看到新数据。各后端维护自己的文件缓存，因此普通事务提交不保证立即跨会话可见。时间范围和部分数值谓词可以跳过页面；其他谓词仍会过滤行，但不具备相同的页面裁剪效果。

### 存储与维护

文件位于 PostgreSQL 数据目录下的 `ts_fdw/<database oid>_<table oid>.ts`。应保护此位置，并通过单独验证的备份恢复流程保存外部文件；FDW 数据并非普通 PostgreSQL 堆页面。

版本化安装 SQL 已创建 `ts_drop_trigger`，在 SQL 删除事件中调用 `ts_handle_drop_foreign_table()`，不要再添加旧用法示例中的第二个触发器。删除外表会移除其文件，但 DROP DATABASE 不触发事件触发器，残留文件须在核实数据库身份后手动清理。`TFILE3` 文件格式拒绝旧格式；应重新创建表并导入旧数据，不能假定支持原地升级。
