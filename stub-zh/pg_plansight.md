## 用法

来源：

- [crates/pg_extension/README.md](https://github.com/egeapak/pg-plansight/blob/62b6d9cda3debe215c39db1d415ca844bff8eed5/crates/pg_extension/README.md)
- [crates/pg_extension/pg_plansight.control](https://github.com/egeapak/pg-plansight/blob/62b6d9cda3debe215c39db1d415ca844bff8eed5/crates/pg_extension/pg_plansight.control)
- [crates/pg_extension/Cargo.toml](https://github.com/egeapak/pg-plansight/blob/62b6d9cda3debe215c39db1d415ca844bff8eed5/crates/pg_extension/Cargo.toml)
- [crates/pg_extension/sql/schema.sql](https://github.com/egeapak/pg-plansight/blob/62b6d9cda3debe215c39db1d415ca844bff8eed5/crates/pg_extension/sql/schema.sql)
- [crates/pg_extension/sql/privileges.sql](https://github.com/egeapak/pg-plansight/blob/62b6d9cda3debe215c39db1d415ca844bff8eed5/crates/pg_extension/sql/privileges.sql)
- [docs/CONFIGURATION.md](https://github.com/egeapak/pg-plansight/blob/62b6d9cda3debe215c39db1d415ca844bff8eed5/docs/CONFIGURATION.md)

`pg_plansight` 0.2.0 在 PostgreSQL 内采集查询计划与累计执行统计。发布文档列出 PostgreSQL12–18 的包，并说明在16上完成了端到端采集验证。Cargo 清单还含有 PG19 特性，但这本身不能证明 PG19 发布包已通过验证。

### 手动分析

由超级用户安装不可迁移的扩展。手动导入和 SQL 辅助函数无需预加载即可使用：

```sql
CREATE EXTENSION pg_plansight;
SELECT plansight_format('select count(*) from pg_class');
SELECT plansight_fingerprint('select * from pg_class where oid = 42');
SELECT * FROM plansight.statements_summary ORDER BY total_time_ms DESC;
SELECT * FROM plansight_check();
```

`plansight_ingest(text)` 接收 auto_explain 日志文本，返回写入的不同查询组数量。`plansight.statements` 保存代表性 SQL、计划与 JSON 分析；`plansight.top_by_total_time` 按累计耗时排序，`plansight.query_timeline` 提供小时级聚合。

### 自动采集

自动采集需要预加载、后台工作进程和重启。应在 `plansight.database` 指定的数据库中安装 SQL 扩展：

```ini
shared_preload_libraries = 'pg_plansight'
plansight.database = 'postgres'
plansight.capture_mode = 'hook'
plansight.sample_rate = 0.1
plansight.min_duration_ms = 100
```

`plansight.capture_mode` 默认为 off。hook 模式通过执行器钩子直接采集；log 模式读取 auto_explain 日志，还需将 auto_explain 配置为带分析信息的文本计划。两种模式互斥。修改工作进程数据库后，需要重启工作进程或服务器。

### 限制与访问控制

`plansight_capture_stats()` 报告环形缓冲区积压、采集与丢弃计数及最近清空时间。丢弃计数上升说明有界采样器正在丢失记录。`plansight.capture_plan` 和 `plansight.track_timing` 控制计划与计时开销；应在所选采样率下测量实际成本。监控权限授予 pg_read_all_stats，而修改与重置函数撤销了 PUBLIC 权限。SQL 和计划文本可能包含敏感值。

`plansight_reset()` 清除已存统计；`plansight_reset_stats()` 清除扩展自身的计数。`plansight_pgss_view()` 可创建关联 pg_stat_statements 的视图，转储恢复后需再次调用。替换库前应备份保留的表并阅读对应版本的升级说明。采集结果是采样统计，不能作为审计日志。
