## 用法

来源：

- [项目说明](https://github.com/spa-28/pg_logtap/blob/f50db593bc7745deb87619b9b9dfd19135173320/README.md)
- [扩展控制文件](https://github.com/spa-28/pg_logtap/blob/f50db593bc7745deb87619b9b9dfd19135173320/pg_logtap.control)
- [安装脚本](https://github.com/spa-28/pg_logtap/blob/f50db593bc7745deb87619b9b9dfd19135173320/sql/pg_logtap--0.6.2.sql)

`pg_logtap` 将 PostgreSQL 日志写入共享内存环形缓冲区，可按配置发送到外部收集器。上游验证了 PostgreSQL 15 至 18。

### 启用与检查

把 `pg_logtap` 追加到现有的 `shared_preload_libraries` 列表并重启 PostgreSQL。用超级用户创建 SQL 对象后，可查看交付计数和最近的日志。

```sql
CREATE EXTENSION pg_logtap;
SELECT * FROM pg_logtap_delivery;
SELECT unnest(pg_logtap_dump(10));
```

`pg_monitor` 可查看计数，`pg_logtap_dump` 默认仅供所有者执行。采集的错误、SQL 和上下文可能含有其他会话的数据。`log_min_messages` 控制哪些事件进入日志。
