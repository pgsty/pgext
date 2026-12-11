## 用法

来源：

- [README.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/README.md)
- [extension/postgresql_openai.control](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/postgresql_openai.control)
- [LICENSE](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/LICENSE)
- [extension/ai_fdw--0.2.0.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/ai_fdw--0.2.0.sql)
- [extension/postgresql_openai--0.4.7.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/postgresql_openai--0.4.7.sql)
- [docs/compatibility.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/compatibility.md)
- [docs/security_model.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/security_model.md)
- [docs/structured_query.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/structured_query.md)

`postgresql_openai` 0.4.7 在固定的 `ai` 模式中提供模型配置、文档知识及结构化查询接口，传输依赖 `ai_fdw` 0.2.0。

### 启用与配置

已核对的源码构建覆盖 Linux 上的 PostgreSQL 17–19。由管理员安装匹配的原生库及 SQL 文件。本扩展族依赖 `http`，必须安装 `ai_fdw.so` 和 libcurl；未要求预加载。

```sql
CREATE EXTENSION ai_fdw CASCADE;
CREATE EXTENSION postgresql_openai;
SELECT extname, extversion FROM pg_extension
WHERE extname IN ('ai_fdw', 'postgresql_openai') ORDER BY extname;
```

模型调用前需配置 FOREIGN SERVER 目标与 USER MAPPING 凭据。调用者需要服务器 USAGE、获授权的用户映射及 SQL 接口权限。密钥绑定还限制端点与允许的角色；重定向会被拒绝。

### 提取结构化行

加载获授权的文档并配置模型后，可在事务中调用 `ai.llm_query_cursor(p_instruction,p_document_ids,p_profile,p_skill)`，随后读取返回的游标。`ai.llm_query` 返回记录，需要 JSON 模式及完全匹配的 SQL 列定义列表。语义外部表将同一引擎暴露为关系。

文档访问需要所有者或读取角色成员身份及相应列的 SELECT 权限。结构化查询要求可读写事务；只读模式下会在调用外部服务前返回 SQLSTATE `25006`。`ai.llm_query_run` 中的日志随事务提交或回滚，但外部请求不会回滚。

模型输出接受结构与类型校验，但不保证事实正确。限制包括 32 列、1,000 行及 1 MiB 结构化响应。不同 Foreign Scan 节点可能分别发送请求。执行托管变更前，应审查生成 SQL 及独立验证证据。
