## 用法

来源：

- [README.md](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/README.md)
- [impala_fdw.control](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/impala_fdw.control)
- [LICENSE](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/LICENSE)
- [Makefile](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/Makefile)
- [sql/impala_fdw--0.1.1.sql](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/sql/impala_fdw--0.1.1.sql)
- [src/impala_fdw.c](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/src/impala_fdw.c)
- [src/exec_impala.cpp](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/src/exec_impala.cpp)
- [src/exec_kudu.cpp](https://github.com/weathership/impala_fdw/blob/32d5041f34b1ef0ea7f909a35ec08ab54e62b6c7/src/exec_kudu.cpp)

`impala_fdw` 将远端 Kudu 数据映射为 PostgreSQL 外部表。项目面向 PostgreSQL 16。README 仍将扫描功能列为开发计划，但此提交已实现 HS2 和 Kudu 两种扫描回调。建议按预览版本评估。

### 读取已有表

安装用 Apache Thrift 和 Boost 构建的模块，使用超级用户完成以下配置。示例假定隔离的本机测试环境已启动免认证的 Impala HS2 服务，且有一张由 Kudu 存储、列定义相符的 `default.events` 表。

```sql
CREATE EXTENSION impala_fdw;
CREATE SERVER impala_lab FOREIGN DATA WRAPPER impala_fdw
  OPTIONS (host '127.0.0.1', port '21050', auth 'nosasl');
CREATE USER MAPPING FOR CURRENT_USER SERVER impala_lab;
CREATE FOREIGN TABLE kudu_events (id bigint, label text)
  SERVER impala_lab
  OPTIONS (database 'default', table 'events', access 'impala_sql');
SELECT id, label FROM kudu_events WHERE id = 42;
```

### 访问路径与权限

`nosasl` 仅适合隔离的测试环境。使用 Kerberos 时，在用户映射中配置主体与凭据。给读者配置合适的映射，只授予必要的服务器 `USAGE` 和表 `SELECT` 权限。

`impala_sql` 路径通过 HS2 发起查询。直接使用 `kudu_scan` 需要构建时链接 `libkudu_client`，且能连接 Kudu 主节点。用 `EXPLAIN` 查看所选路径。`impala_fdw_exec` 可以修改远端范围分区，应限制其执行权限。
