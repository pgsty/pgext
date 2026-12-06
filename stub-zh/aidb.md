## 用法

来源：

- [CVE-2026-141488](https://www.enterprisedb.com/docs/security/advisories/cve2026141488/)
- [AIDB 7.9.0](https://www.enterprisedb.com/docs/aidb/latest/release-notes/7/aidb_7.9.0_rel_notes/)
- [AIDB 7.10.0](https://www.enterprisedb.com/docs/aidb/latest/release-notes/7/aidb_7.10.0_rel_notes/)

- [AIDB 官方文档](https://www.enterprisedb.com/docs/aidb/7/)
- [官方配置指南](https://www.enterprisedb.com/docs/aidb/7/install/configure/)
- [官方 pipeline 指南](https://www.enterprisedb.com/docs/aidb/7/data-pipelines/)

`aidb` 是 EDB 的 in-database AI pipeline 扩展，用于对 PostgreSQL 数据执行解析、切块、embedding、index、retrieval、reranking 与 generation。

### 启用与访问

安装 AIDB 7，预加载、重启，并通过 `CASCADE` 创建扩展及其所需 `vector` 依赖：

```ini
shared_preload_libraries = 'aidb'
```

```sql
CREATE EXTENSION aidb CASCADE;
GRANT aidb_users TO app_user;
```

`aidb_users` 授予 AIDB routine 访问权，但不授予应用表权限；source/target table privilege 必须单独授予。PGD 用户创建后还必须调用 `aidb.bdr_setup()`。

### 创建并查询 Pipeline

```sql
SELECT aidb.create_pipeline(
  name               => 'support_kb',
  source             => 'support_articles',
  source_key_column  => 'id',
  source_data_column => 'body',
  step_1             => 'KnowledgeBase',
  step_1_options     => aidb.knowledge_base_config(
    model       => 'bge-small-en-v1.5-f16',
    data_format => 'Text'
  ),
  auto_processing    => 'Disabled'
);

SELECT aidb.run_pipeline('support_kb');
SELECT * FROM aidb.retrieve_text('public.pipeline_support_kb', 'connection exhaustion', 3);
```

### 资源与安全边界

模型可能在首次使用时下载，推理会消耗 backend/background-worker CPU、内存与存储。应限制 pipeline role、source-table privilege、model provenance、network egress、concurrency 与 threading。外部文件或 object storage 还依赖 EDB `pgfs`；由于该 provider identity 与同名但无关的开源扩展冲突，必须验证安装软件包，不能只依赖名称。

### 7.10.0 升级与所有权

AIDB 7.10.0 要求匹配的当前 PostgreSQL 小版本，例如 18.7；软件包本身不强制此先决条件。应同时升级服务器与 AIDB，再在每个已安装的数据库执行 `ALTER EXTENSION aidb UPDATE`。若保留较早的服务器小版本，安全公告将 7.9.0 列为兼容且已修复的替代版本。

修改和运行流水线需要能够通过 SET ROLE 切换到所有者。升级后应复核代理、工具的所有权及自定义函数授权。编码函数现在返回 vector 而非 real[]，依赖对象可能阻止升级；应保存定义并按文档迁移，不使用 DROP EXTENSION 或级联删除。升级前检查所有者已不存在的流水线，因为它们的触发器可能拒绝对源表的写入。

配置表与历史表现在纳入 pg_dump，缓存、指标和遥测仍被排除。若更新时警告 pg_agents 命名空间 ID 不符合约定，应遵循发行说明中的专门代理记忆迁移流程，并验证恢复。

### MCP 认证安全公告

2026 年 12 月 3 日公布的 CVE-2026-141488 影响 AIDB 7.7.0–7.8.0 中已启用的 MCP 端点：若它的本地 PostgreSQL 连接匹配 peer、trust 或 ident 认证，HTTP 密码实际上不会被检查。端点默认关闭，仅预加载 AIDB 不会启用端点。

AIDB 7.9.0 及以后版本拒绝未验证密码便获准的连接。应为 MCP 角色配置密码认证，并核对匹配的本地连接规则。修复后的端点要求 PostgreSQL 16 及以上版本，此限制针对端点，不代表所有 AIDB 功能的要求。升级前可设置 `edb.endpoints_mcp_enabled = off` 并重新加载配置来关闭端点，同时限制其端口访问。调整认证规则时，应兼顾本地管理连接。
