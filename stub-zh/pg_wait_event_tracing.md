## 用法

来源：

- [README.md](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/README.md)
- [pg_wait_event_tracing.control](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/pg_wait_event_tracing.control)
- [LICENSE](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/LICENSE)
- [pg_wait_event_tracing--1.0.sql](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/pg_wait_event_tracing--1.0.sql)
- [SOURCES.origin](https://github.com/DmitryNFomin/pg_wait_event_tracing/blob/a011df900b3c41c7a480beceef67e42ea1141eac/SOURCES.origin)

`pg_wait_event_tracing` 1.0 需要在 PostgreSQL 20 开发版源码上应用 CF 6984 v18 内核补丁。原版 PostgreSQL 19 与未打补丁的 PostgreSQL 20 均不兼容；上游来源记录文件列出了实际测试的内核修订。

### 启用采集

将该库加入现有预加载列表并重启补丁版服务器，然后由管理员安装 SQL 对象。不支持仅在会话中加载。

```ini
shared_preload_libraries = 'pg_wait_event_tracing'
```

```sql
CREATE EXTENSION pg_wait_event_tracing;
SET pg_wait_event_tracing.capture = 'stats';
SELECT pg_sleep(0.01);
SELECT * FROM pg_stat_wait_event_timing;
SELECT * FROM pg_stat_wait_event_totals;
```

### 统计、轨迹与限制

采集默认 `off`，由超级用户选择 `stats` 或 `trace`。`pg_backend_wait_event_trace` 展示当前会话环形缓冲区，`pg_wait_event_trace_by_statement(procnumber)` 按语句汇总。`pg_wait_event_snapshot()` 与 `pg_wait_event_diff(a,b,include_idle)` 比较实例总量；调用 `pg_wait_event_report(seconds,include_idle)` 的会话应关闭自身采集。

多数视图和轨迹读取函数要求 `pg_read_all_stats`。全局重置和孤立环清理函数要求超级用户权限。实例总量重置不受事务回滚保护。服务器重启后总量从零开始，不同启动周期的快照不能比较。

视图仅显示已排空记录，空闲会话的数据可能滞后；`pg_wait_event_tracing.drain_at_idle` 可减小这种延迟。环与缓冲区容量有限，应检查溢出计数，并在启动前设置 `pg_wait_event_tracing.trace_ring_size` 和 `pg_wait_event_tracing.max_tranches`。轨迹的语句归属存在歧义，不能视为完整审计日志。
