## 用法

来源：

- [项目说明](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/README.md)
- [扩展控制文件](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/pg_relay.control)
- [初始安装脚本](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/sql/pg_relay--1.0.sql)
- [1.5 升级脚本](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/sql/pg_relay--1.4--1.5.sql)

`pg_relay` 把事件写入同一数据库事务中的持久队列。提交后，独立的 Processor 进程轮询队列、执行通道注册的 SQL 并记录结果。事务回滚也会撤销入队操作。

### 基本用法

```sql
CREATE EXTENSION pg_relay;
SELECT pgrelay.register('calibration_example', 'SELECT $1::bigint');
SELECT pgrelay.notify('calibration_example', '42');
```

上游支持自行部署的 PostgreSQL 15 及以上版本。扩展固定安装在 `pgrelay` 模式中。安装时使用管理员角色，注册通道的角色需要对应权限。发布标签为 1.5.0，SQL 扩展版本为 1.5。

### 运行条件

启动 `pg_relay` 可执行程序，配置它连接到同一个数据库，并赋予运行角色处理队列所需的权限。仅执行建扩展语句不会启动 Processor。处理完成后可在 `pgrelay.log` 查看结果。
