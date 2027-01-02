## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/CHANGELOG.md)
- [pg_limit_runway.control](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway.control)
- [pg_limit_runway--0.10.0.sql](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway--0.10.0.sql)
- [pg_limit_runway--0.9.0--0.9.1.sql](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway--0.9.0--0.9.1.sql)
- [pg_limit_runway--0.9.1--0.10.0.sql](https://api.pgxn.org/src/pg_limit_runway/pg_limit_runway-0.10.0/pg_limit_runway--0.9.1--0.10.0.sql)
- [README.md](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/README.md)
- [pg_limit_runway.control](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/pg_limit_runway.control)
- [INSTALL.md](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/CHANGELOG.md)
- [pg_limit_runway--0.9.0.sql](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/pg_limit_runway--0.9.0.sql)
- [pg_limit_runway--0.8.0--0.9.0.sql](https://github.com/apjapj/pg_limit_runway/blob/1a691f34a002a09a123085d6adcbd133a98566ac/pg_limit_runway--0.8.0--0.9.0.sql)

`pg_limit_runway` 0.10.0 跟踪数据库硬限制，根据采样速率预测耗尽时间。这个纯 SQL 扩展支持 PostgreSQL 14–19，需由超级用户安装，无需预加载或重启。

### 查看余量

```sql
CREATE EXTENSION pg_limit_runway;
SELECT * FROM limit_runway_findings();
SELECT * FROM limit_runway_unwatched();
```

目录读取器覆盖序列、identity 范围、较窄的外键列、事务与 MultiXact 年龄、分区余量、复制槽保留、连接余量和角色密码到期。无法监测的对象与缺失速率会显式列出；没有诊断结果不证明所有资源限制都安全。按速率预测日期需要重复调度采样，不同时间窗口可能给出不同结果。

### 权限与调度

应按文档授予对象、函数权限、统计信息访问和序列权限。采样、修剪和告警另需写权限及外部调度。操作辅助函数只返回供审阅的命令，不自动修复。生成的脚本安装路径适用于无法安装扩展文件的环境，不应与同库 CREATE EXTENSION 混用。

### PostgreSQL 19 的锁压力

在 PostgreSQL 19 中，如果自 `stats_reset` 以来 `pg_stat_lock.fastpath_exceeded` 大于零，`limit_runway_findings()` 会报告 `fast-path overflow`。应结合实际负载检查 `max_locks_per_transaction`。这条结果表示观察到的压力，不生成自动修复命令，也不触发通知。PostgreSQL 14–18 跳过此项检查。

### 连接峰值

以具有 `pg_read_all_stats` 权限的角色每分钟调度一次 `limit_runway_sample_connections()`，以捕捉短时连接峰值。默认统计最近七天，无样本时只显示当前连接数。PostgreSQL 18 及以上版本配置 `idle_replication_slot_timeout` 后，还可预测空闲复制槽的失效日期。

### 升级到 0.9.0

安装新文件后，从 0.8.0 升级时执行 `ALTER EXTENSION pg_limit_runway UPDATE TO '0.9.0'`。升级会重建 `limit_runway_findings()`、`limit_runway` 视图和 `limit_runway_text()`。请检查警告并重新执行其中列出的授权语句。

按 `limit_runway.min_span` 的默认设置，只有样本相隔至少一天才会预测耗尽日期。此前的 `no rate yet` 表示按已用比例排名。报告还覆盖应用自行编号的整数键、关系大小和复制槽等集群限制。

### 0.10.0 的变化

新版报告增加共享锁表、`NOTIFY` 队列、TOAST 外置值和包含已删除列在内的列数检查。每分钟运行一次 `limit_runway_sample_connections()` 以捕捉锁和通知队列的峰值。从 0.9.0 升级时，`ALTER EXTENSION pg_limit_runway UPDATE` 会自动依次执行两段迁移并保留授权。
