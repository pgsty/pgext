## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/CHANGELOG.md)
- [pg_wal_pressure.control](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/pg_wal_pressure.control)
- [pg_wal_pressure--0.2.0--0.3.0.sql](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/pg_wal_pressure--0.2.0--0.3.0.sql)
- [pg_wal_pressure--0.3.0.sql](https://api.pgxn.org/src/pg_wal_pressure/pg_wal_pressure-0.3.0/pg_wal_pressure--0.3.0.sql)
- [README.md](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/README.md)
- [pg_wal_pressure.control](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/pg_wal_pressure.control)
- [INSTALL.md](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/CHANGELOG.md)
- [pg_wal_pressure--0.2.0.sql](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/pg_wal_pressure--0.2.0.sql)
- [pg_wal_pressure--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_wal_pressure/blob/3d4e6cb0251e9665d2dcc9001263c1d1c6a95817/pg_wal_pressure--0.1.0--0.2.0.sql)

`pg_wal_pressure` 排查复制槽、归档失败或消费滞后造成的 WAL 积压。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份在主库执行示例。扩展本身无需预加载或重启。

```sql
CREATE EXTENSION pg_wal_pressure;
SELECT * FROM wal_pressure_text();
```

结合保留字节数、发送进度和最近一次成功归档判断原因。报告不估算剩余磁盘空间。读取者需要查询函数的 `EXECUTE` 权限。需要查看会话详情时再授予 `pg_read_all_stats`。`wal_pressure_command()` 只输出建议。删除非活跃复制槽可能导致消费端必须重新同步，应先确认归属和恢复方案。

### 升级到 0.2.0

安装新文件后，从 0.1.0 升级时执行 `ALTER EXTENSION pg_wal_pressure UPDATE TO '0.2.0'`。用 `wal_pressure_archive()` 查看最近一次归档成功时间和最早待归档文件的等待时长。没有 `pg_monitor` 时，队列长度显示为 `NULL`。定期执行 `wal_pressure_sample()`，再用 `wal_pressure_checkpoints(interval)` 比较一段时间内的检查点压力。

### 0.3.0 的变化

用 `wal_pressure_generation(window, baseline)` 对比近期与历史采样的 WAL 生成速率。若已启用 `pg_stat_statements`，可用 `wal_pressure_writers(window, limit)` 按 WAL 写入量排列语句。单纯的回放延迟不再触发备库告警。应检查已发送的 WAL 是否仍在等待刷盘，以及备库上次回复的时间。
