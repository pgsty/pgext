## 用法

来源：

- [README.md](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/README.md)
- [pg_change_tracking.control](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/pg_change_tracking.control)
- [pg_change_tracking--0.0.1.sql](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/pg_change_tracking--0.0.1.sql)
- [usage.md](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/docs/usage.md)
- [architecture.md](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/docs/architecture.md)
- [Makefile](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/Makefile)

`pg_change_tracking` 是用于增量同步的 PostgreSQL 18 原型。独立进程 `pgct_consumer` 通过逻辑解码记录变化。请在测试集群中设置 `wal_level = logical` 并预留复制槽和 WAL 发送进程。修改这些启动参数后需重启，无需预加载扩展库。

由超级用户安装，表所有者或超级用户注册表。以下示例准备一张带主键的表和显式发布。

```sql
CREATE EXTENSION pg_change_tracking;
CREATE TABLE public.products (id integer PRIMARY KEY, name text);
SELECT change_tracking.enable('public.products');
CREATE PUBLICATION pgct_pub FOR TABLE public.products;
```

在初始化前选定所有表。按用法指南准备首次复制脚本，用该脚本、发布和持久复制槽运行 `pgct_consumer bootstrap`，再持续运行 `pgct_consumer stream`。监控消费延迟和滞留的 WAL。

在可重复读快照中读取 `change_tracking.current_version()`，将上次检查点传给自动生成的 `changes_<id>` 函数。每个变化的键最多返回一行，包括删除的键。若检查点早于 `change_tracking.min_valid_version`，需要重新全量同步。将目标端变更与新检查点一并提交。
