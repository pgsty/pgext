## 用法

来源：

- [AlohaDB 21.11 README](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.11.0/README.md)
- [1.0 to 1.1 SQL](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/pg_agentmem--1.0--1.1.sql)


- [pg_agentmem upgrade SQL](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/pg_agentmem--1.1--1.2.sql)


- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/LICENSE)
- [pg_agentmem.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/pg_agentmem.control)
- [pg_agentmem--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/pg_agentmem--1.0.sql)
- [Makefile](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/Makefile)
- [agentmem_tenancy.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/sql/agentmem_tenancy.sql)
- [agentmem_recall.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/v21.7.0/contrib/pg_agentmem/sql/agentmem_recall.sql)

`pg_agentmem` 1.2 保存版本化的智能体长期记忆和实体关系，使用向量、关键词、图关系、时近性和重要性分数进行混合检索。

本节适用于 AlohaDB 21.7.0（PostgreSQL 18 分支）附带的模块。AlohaDB 自 21.11 起将 `pg_agentmem` 移入 Pro 版，21.10 及更早版本的源码仍按 MIT 许可提供。上游尚未确认与原版 PostgreSQL 的兼容性。

### 保存与检索

SQL/PLpgSQL 扩展使用 AlohaDB 内核的 `vector` 类型，没有声明依赖独立的 `vector` 扩展。control 设置了 `superuser=false`，但未标记为可信扩展，安装者仍须具备创建相应对象和使用语言的权限。无需预加载或重启。

```sql
CREATE EXTENSION pg_agentmem;
SELECT agentmem_remember(
  tenant_id => 'demo', user_id => 'user-1', agent_id => 'helper',
  content => 'The user prefers concise answers.', kind => 'fact');
SELECT id, content, score FROM agentmem_recall(
  tenant_id => 'demo', user_id => 'user-1', agent_id => 'helper',
  query => 'answer preferences', k => 5, read_only => true);
```

`agentmem_update` 创建新版本，`agentmem_history` 读取版本历史。`agentmem_forget` 默认软删除记忆，`hard=true` 则删除其历史。`agentmem_context` 在近似提示词 token 预算内组织检索内容，并不是特定模型的精确分词器。

### 范围与安全

1.2 通过 `agentmem_grant(role, tenant_id, read_only)` 增加角色与租户绑定及 RLS。绑定角色可读取自己的租户与全局 NULL 租户行，只能写入自己的租户；API 自动补入租户，访问其他租户返回 SQLSTATE 42501。未绑定角色及表所有者仍不受此限制。用户、智能体和会话参数仍是调用者选择的过滤条件，不是身份认证。服务不可信租户前须检查角色成员关系与继承范围。`agentmem_revoke(role)` 撤销授权及绑定。

检索默认更新访问计数，在只读事务中应设置 `read_only=true`。可选的 `pg_embeddings` 提供嵌入，`pg_graph` 提供图集成；手动嵌入和关键词检索无需这些可选模块。应保持嵌入维数与模型一致。混合排名属于启发式方法，返回文本仍应作为不可信的应用输入处理。

### 摄取、队列与升级

`agentmem_ingest()` 通过可选 `pg_nl2sql`，或签名为 `(text,jsonb) RETURNS jsonb` 的自定义提取器，将文本或消息转换为拟议记忆变更。实现根据所给范围检查修改，并以调用者权限执行；模型输出仍不可信，将文本发给外部模型可能泄露内容。敏感负载应先通过 dry_run 审查变更。

`agentmem_enqueue()` 记录任务，`agentmem_process_queue()` 在各自子事务中处理每项并进行有限重试，应检查失败及队列统计。`agentmem_schedule()` 需要可选的 `pg_cronjobs`，也可由外部调度器调用处理函数。`agentmem_enqueue_from_traces()` 另需 `pg_agenttrace`；基本记忆存储不依赖这些可选集成。

备份记忆和角色绑定，安装匹配 SQL 文件，再通过所附 1.0 至 1.1 至 1.2 链执行 `ALTER EXTENSION pg_agentmem UPDATE TO '1.2'`。明确绑定各服务角色并验证跨租户访问被拒绝；升级本身不会限制已有未绑定角色。
