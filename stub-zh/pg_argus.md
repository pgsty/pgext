## 用法

来源：


- [README.md](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/README.md)
- [crates/pg_argus/Cargo.toml](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/crates/pg_argus/Cargo.toml)
- [crates/pg_argus/pg_argus.control](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/crates/pg_argus/pg_argus.control)
- [crates/pg_argus/src/lib.rs](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/crates/pg_argus/src/lib.rs)
- [crates/pg_argus/src/status.rs](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/crates/pg_argus/src/status.rs)
- [crates/pg_argus/src/guc.rs](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/crates/pg_argus/src/guc.rs)
- [crates/pg_argus/src/collector.rs](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/crates/pg_argus/src/collector.rs)
- [docs/design.md](https://github.com/gabrosys/pg_argus/blob/f5ce044270d3cbad26b9639cb185169514647b8d/docs/design.md)

`pg_argus` 在 PostgreSQL 内定时运行 SQL 查询，通过 OTLP/HTTP 导出 OpenTelemetry 指标。0.3.0 发布将仓库内 crate 和软件包统一到同一发行版本，独立的 SQL/控制文件版本为 1.0。支持 Linux amd64、arm64 上的 PostgreSQL 18、19，仍属于早期预览版本。

### 启用采集

安装匹配的库后，由管理员创建监控角色。采集器使用配置角色的数据库权限，不使用客户端密码，也不占用普通客户端连接槽。

```sql
CREATE ROLE argus_monitor NOLOGIN IN ROLE pg_monitor;
```

将库加入现有预加载列表，并配置接收端与查询文件：

```ini
shared_preload_libraries = 'pg_argus'
pg_argus.role = 'argus_monitor'
pg_argus.otlp_endpoint = 'https://collector.example.internal:4318'
pg_argus.metrics_files = '/etc/pg_argus/queries.yaml'
```

将 `max_worker_processes` 增加 2 加上 `pg_argus.max_collectors` 的值（默认 2），随后重启 PostgreSQL。保留 `shared_preload_libraries` 中已有的其他项目。查询文件使用 CloudNativePG Monitoring 自定义查询格式。监控角色需要连接目标数据库及读取查询对象的权限；CloudNativePG 环境可能需要显式授予数据库 `CONNECT` 权限。

### 查看工作进程

预加载即可启动采集。创建扩展是可选步骤，用于在固定的 `argus` 模式中提供状态函数；此操作要求超级用户，且库必须已经预加载。

```sql
CREATE EXTENSION pg_argus;
SELECT * FROM argus.status();
```

启动器调度各数据库的采集器，并在共享内存中维护当前样本；独立导出器负责网络 I/O。采集器采用带语句与锁等待限制的只读事务，拒绝使用超级用户作为监控角色。若仪表盘需要 CloudNativePG 的指标名称，可将 `pg_argus.metric_prefix` 设置为 `cnpg`。

### 运行边界

该源码处于预览阶段，生产可用性仍待验证。所审阅修订仅实现指标导出：查询事件与服务器日志导出仍属于设计内容，尽管状态列已为其预留位置。导出失败不会阻塞 SQL 采集，但样本并非持久投递队列。应按服务器配置保护查询文件、TLS 材料及接收端设置，避免导出敏感查询结果或产生无界的标签基数。
