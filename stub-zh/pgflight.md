## 用法

来源：

- [README.md](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/README.md)
- [extension/pgflight.control](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/extension/pgflight.control)
- [LICENSE](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/LICENSE)
- [extension/pgflight--1.0.sql](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/extension/pgflight--1.0.sql)
- [docker/postgres/Dockerfile](https://github.com/AkhileshTandur/pgflight/blob/c523e04c0d8ba9f22d0c63f067708788691e65eb/docker/postgres/Dockerfile)

`pgflight` 1.0 是上游迁移实验环境中的锁遥测扩展，通过 SPI 提供当前锁等待信息。SQL 接口本身不执行迁移，也不管理故障转移。参考环境使用 PostgreSQL 17。

### 查看锁等待

```sql
CREATE EXTENSION pgflight;
SELECT pid, relation_name, mode, wait_seconds, blockers
FROM public.pgflight_lock_waits()
ORDER BY wait_seconds DESC;
```

安装需要管理员权限。对象位于 `public`，扩展不可迁移模式且无需预加载。函数撤销了 `PUBLIC` 执行权限，并授权给 `pg_monitor`；超级用户仍可访问。函数易变且不能并行执行。

结果包含等待进程编号、关系名、锁模式、等待时长及阻塞进程编号。没有等待仅代表查询时刻的状态，其他会话随后仍可能获取冲突锁。迁移的锁超时与语句超时需要另行配置。
