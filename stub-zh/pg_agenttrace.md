## 用法

来源：

- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/LICENSE)
- [pg_agenttrace.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_agenttrace/pg_agenttrace.control)
- [pg_agenttrace--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_agenttrace/pg_agenttrace--1.0.sql)
- [Makefile](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_agenttrace/Makefile)
- [pg_agenttrace.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.2.0/contrib/pg_agenttrace/sql/pg_agenttrace.sql)

`pg_agenttrace` 1.0 保存 OpenTelemetry 智能体追踪，提供跨度树和用量汇总，并可根据管理员维护的价格表估算生成式 AI 成本。

这些是 AlohaDB 21.2.0（PostgreSQL 18 分支）的预览模块，尚未确认与原版 PostgreSQL 的兼容性。

### 启用与摄取

由超级用户将 SQL/PLpgSQL 扩展安装到固定的 `agenttrace` 模式。直接通过 SQL 摄取无需预加载或重启；可选的 HTTP 接收端由独立的 `pg_restapi` 提供。

```sql
CREATE EXTENSION pg_agenttrace;
SELECT agenttrace.agenttrace_ingest_span(
  '0123456789abcdef0123456789abcdef', '0123456789abcdef',
  'agent.run', now(), service_name => 'agent-demo');
SELECT * FROM agenttrace.agenttrace_tree(
  agenttrace.agenttrace_trace_id('0123456789abcdef0123456789abcdef'));
SELECT * FROM agenttrace.agenttrace_rollup(interval '1 hour', now() - interval '1 day', now());
```

`agenttrace_ingest_otlp(jsonb)` 接受 OTLP/JSON ExportTraceServiceRequest，返回新插入的跨度数，相同标识重复写入具有幂等性。`agenttrace_ingest_span` 接受 32 位十六进制追踪 ID 和 16 位十六进制跨度 ID；无效标识或时间戳会使调用失败。

### 权限与保留

扩展表和函数撤销了 PUBLIC 访问，管理员通过 `agenttrace_grant_writer` 和 `agenttrace_grant_reader` 显式授予角色权限。摄取函数以 SECURITY DEFINER 运行，并固定搜索路径；这些授权控制数据库访问，不提供按租户隔离。追踪可能包含提示词、工具参数和凭据，应限制读写角色并在源头脱敏。

数据按 UTC 日分区。自动建分区接受过去 31 天至未来 2 天的日期，每批最多创建 4 个新日期的分区。管理员可用 `agenttrace_ensure_partitions` 预建日期范围，以 `agenttrace_drop_partitions` 清理旧数据；删除分区会永久删除其中的跨度。迟到或越界数据需要明确的保留与分区处理。

价格表初始为空，无法估算不等于成本为零。图注册、同步及 Parquet 导出属于可选集成，要求匹配的 AlohaDB 模块和权限。应保留数据库备份，汇总和导出的分区不能代替原始追踪数据。
