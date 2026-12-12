## 用法

来源：

- [README.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/README.md)
- [kingres_timepart.control](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/kingres_timepart.control)
- [kingres_timepart--0.5.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/kingres_timepart--0.5.sql)
- [upgrade.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/docs/guide/upgrade.md)
- [limitations.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/docs/guide/limitations.md)
- [kingres_timepart--0.1--0.2.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/kingres_timepart--0.1--0.2.sql)
- [kingres_timepart--0.2--0.3.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/kingres_timepart--0.2--0.3.sql)
- [kingres_timepart--0.3--0.4.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/kingres_timepart--0.3--0.4.sql)
- [CHANGELOG.md](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/kingres/CHANGELOG.md)
- [kingres_timepart--0.4--0.5.sql](https://github.com/KingresDB/Kingres/blob/kingres-0.4.0-pg19/contrib/kingres_timepart/kingres_timepart--0.4--0.5.sql)

`kingres_timepart` 0.5 通过 SQL 和 PL/pgSQL 管理时间范围分区的创建、列存转换和保留，支持普通表及使用 `kingres_shard` 0.12 的用户分区分布式表。源码面向 PostgreSQL 18.7 和 19.0。扩展自身没有共享库、预加载配置或后台调度器。

### 定义并检查策略

安装会创建事件触发器，因此需要超级用户。示例属于管理操作，保留策略可能删除旧分区。应先检查计划，并在事务块外调用过程。

```sql
CREATE EXTENSION kingres_timepart;
CREATE TABLE public.events (ts timestamptz, payload text) PARTITION BY RANGE (ts);
SELECT kingres.timepart_set_policy(
    'public.events', '1 day', create_ahead => '7 days', retention => '30 days'
);
SELECT * FROM kingres.timepart_plan('public.events');
CALL kingres.timepart_run('public.events');
```

表必须使用单一普通 `date`、`timestamp` 或 `timestamptz` RANGE 分区键；普通表可在满足下述 0.5 版检查的前提下拥有 DEFAULT 分区。时间网格默认使用 UTC，并区分日历日与固定小时。不对齐的分区会报告，不会自动转换或清理。

### 维护与权限

获得显式授权的所有者可配置策略，并使用 `kingres.create_time_partitions`、`kingres.drop_old_time_partitions`、`kingres.timepart_plan` 和 `kingres.timepart_check`。`kingres.timepart_policies` 与运行历史视图按所有者过滤状态。必须由外部调用者或控制平面执行，策略才会运行。

运行驱动默认受限。超级用户可通过 `kingres.timepart_grant_driver` 授予文档定义的所有者驱动权限，使所有者运行自己的表，而不授予不受限的维护权限。操作之间会提交，失败不会回滚此前工作。超级用户维护其他所有者的表时还需经过所有者代码检查；授权或确认前应了解文档中的信任边界。

### 转换、分布与升级

`kingres.convert_partition` 用列存或行存副本替换一个叶分区；`kingres.convert_old_partitions` 逐个转换满足条件的叶分区，每个分区独立提交。列存转换需要 `kingres_columnar` 0.2，并在所有参与节点预加载它的库。转换前应检查索引、依赖和存储限制。

早于转换的快照，如果在交换完成后才首次读取表，可能看到被替换分区为空；这影响 REPEATABLE READ、SERIALIZABLE 以及导出的快照。应避开长时间持有快照的读取安排转换。

分布式策略在映射组主节点运行，通过分布式 DDL 创建或清理分区。这些策略要求 `kingres_shard` 0.9 或更高版本。KingresDB 0.4.0 随附的是 0.12。先升级所有节点的软件包，再逐库更新扩展。转换带索引的分区前，应先升级列存扩展。保留策略可以删除或分离分区。

### 0.4：遵循功能锁

版本 0.4 在设置策略、创建和删除时间分区、接管分区及开始策略运行时检查 `kingres.feature_set`。若其他已登记扩展锁定 timepart，操作以 `KE007` 失败，并提示冲突原因；已有数据仍可读取，移除策略仍可执行。没有安装 `kingres_shard` 时，不存在此功能锁，原有行为继续适用。

### 0.5：DEFAULT 分区检查

0.5 允许为带 DEFAULT 分区的普通范围分区表配置策略；带 DEFAULT 分区的分布式表仍不受支持。策略被接受，并不保证以后创建分区时一定成功。

`kingres_timepart.default_scan_max_mb` 默认为 0，仅允许在默认分区为空时创建相邻分区。设置正数上限后，只有未超过大小上限且不含新范围内记录的非空默认分区，才允许扫描后继续。检查与挂接过程会对默认分区持有排他锁。维护前应查看 `kingres.timepart_default_check` 和 `kingres.timepart_check`。

某个范围受阻后，该次运行会跳过后续创建操作并产生部分完成结果，但保留策略和转换操作仍会继续。系统不会自动迁出默认分区中的记录。应审阅文档所述并发边界和锁开销，并明确处理错放的记录。安装匹配文件后，执行 `ALTER EXTENSION kingres_timepart UPDATE TO '0.5'`；新 SQL 升级会保留现有策略。
