## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_pinecone/pg_pinecone-0.16.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_pinecone/pg_pinecone-0.16.0/CHANGELOG.md)
- [pg_pinecone/pg_pinecone.control](https://api.pgxn.org/src/pg_pinecone/pg_pinecone-0.16.0/pg_pinecone/pg_pinecone.control)
- [pg_pinecone/Cargo.toml](https://api.pgxn.org/src/pg_pinecone/pg_pinecone-0.16.0/pg_pinecone/Cargo.toml)
- [pg_pinecone/sql/pg_pinecone--0.15.0--0.16.0.sql](https://api.pgxn.org/src/pg_pinecone/pg_pinecone-0.16.0/pg_pinecone/sql/pg_pinecone--0.15.0--0.16.0.sql)
- [PGSTY PG18 DEB（Debian 12）](https://repo.pigsty.io/apt/pgsql/bookworm/pool/main/p/pg-pinecone/postgresql-18-pg-pinecone_0.15.0-1PGSTY~bookworm_amd64.deb)
- [PGSTY PG18 RPM（EL9）](https://repo.pigsty.io/yum/pgsql/el9.x86_64/pg_pinecone_18-0.15.0-1PGSTY.el9.x86_64.rpm)
- [使用说明](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/README.md)
- [扩展控制文件](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/pg_pinecone/pg_pinecone.control)
- [构建配置](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/pg_pinecone/Cargo.toml)
- [版本变更](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/CHANGELOG.md)
- [SQL 参考](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/docs/reference.md)
- [升级指南](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/docs/runbook.md)
- [托管嵌入教程](https://github.com/pinecone-io/pg_pinecone/blob/v0.15.0/docs/tutorial-gemini-document-search.md)

`pg_pinecone` 0.16.0 支持向量、全文和混合检索。默认的 `native` 引擎在 PostgreSQL 内建索引和查询，无需 API 密钥。也可以选用本地 `pgvector` 引擎，或把索引同步到 Pinecone 的 `remote` 引擎。请以超级用户身份安装扩展，先启用 `vector` 以注册向量运算符类。

### 创建 Native 索引

```sql
CREATE EXTENSION vector;
CREATE EXTENSION pg_pinecone;
CREATE TABLE items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO items VALUES (1, '[1,2,3]'), (2, '[4,5,6]');
SELECT pinecone.create_index('items', 'embedding');
SELECT id FROM items ORDER BY embedding <=> '[1,2,4]' LIMIT 2;
```

`pinecone.create_index` 默认采用余弦距离，对应排序运算符 `<=>`。若要在搜索时按租户过滤，可在建索引时指定 `filter_column`，并在查询中对该列使用等值条件。用 `EXPLAIN` 检查执行计划。对于小表，优化器可能选择顺序扫描。

### 安装与升级

上游 0.16.0 支持 PostgreSQL 17–19，使用 cargo-pgrx 0.20.1。PGSTY 使用 pgrx 0.20.1，为 EL9/10、Debian 12/13 和 Ubuntu 22.04/24.04/26.04 的 x86_64 和 ARM64 提供 PostgreSQL 17–19 软件包。以 PostgreSQL 18 为例，EL 安装 `pg_pinecone_18`，Debian 和 Ubuntu 安装 `postgresql-18-pg-pinecone`，同时安装对应主版本的 pgvector。

从 0.10.0 或更高版本原地升级时，先安装新版本文件，重启 PostgreSQL 以加载新库，再在每个数据库运行 `ALTER EXTENSION pg_pinecone UPDATE`。用 `pinecone.worker_version()` 检查编译版本与已安装版本是否一致。对 0.11.0 之前创建的原生内积索引，还需单独执行 `REINDEX`。旧的 `pinegres` 扩展不支持原地升级。

### 预加载与安全

原生引擎和 `pgvector` 引擎无需预加载。要运行远程同步后台进程，请在 `shared_preload_libraries` 中保留已有库，追加 `pg_pinecone` 并重启 PostgreSQL。远程模式会向 Pinecone 发送向量和元数据，请妥善保管 `pinecone.api_key` 并确认哪些数据允许外发。扩展安装后不能更改所属模式。

### 0.12 的托管文档嵌入

用 `embed` 模型选项跟踪文本列。Pinecone 会在写入和查询时在服务端生成嵌入，无需 pgvector 列或本地 `pinecone.embed` 调用。这会将配置的文本发送到 Pinecone，需要 remote worker 以及通过 `pinecone.set_api_key` 保存的 API 密钥。本地引擎会拒绝 `mode => 'embed'`，因为 PostgreSQL 全文搜索无法运行托管模型。`gemini-embedding-2` 要求 Builder 或更高 Pinecone 套餐，不支持独立 `pinecone.embed` API。

```sql
CREATE TABLE docs (id bigint PRIMARY KEY, body text);
INSERT INTO docs VALUES (1, 'PostgreSQL stores relational data.');
SELECT pinecone.track_docs(
    'docs',
    text_columns => '{"body": {"embed": {"model": "gemini-embedding-2"}}}'
);
SELECT pinecone.flush_docs('docs');
SELECT pinecone.search_docs('docs', 'query text', mode => 'embed');
```

`pinecone.flush_docs` 等待数据投递完成，但远程索引为最终一致，因此立即搜索可能看不到新行。每个索引最多一个文本列可使用 `embed`，且不能同时提供向量列。

### 0.13 的健康检查与端点安全

```sql
SELECT * FROM pinecone.doctor(remote => false);
```

`pinecone.doctor()` 为每项检查返回一行，包含 `check_name`、`status`、`detail` 和 `hint`。检查范围包括库与目录版本、预加载、依赖、凭据选择（不显示密钥）、worker/outbox 状态及失败分区。默认远程检查会向 Pinecone 发送一次带认证的请求；`remote => false` 可避免该请求。

控制平面与数据平面 URL 必须使用 HTTPS，仅回环地址允许 HTTP，且客户端不再跟随重定向。采用非回环 HTTP URL 保存的密钥在加载新库后立即失效，不必等到 SQL 升级；远程调用失败，outbox 暂停。应通过 `pinecone.set_api_key` 改用 HTTPS 端点，再用 `pinecone.outbox_retry` 重试受影响的表。

### 0.15.0 的变化

应用程序应根据具体的 SQLSTATE 处理错误。许多错误原先统一返回 `XX000`，现在会区分参数错误、对象不存在等情况，修复建议放在 `HINT` 中。可以用 `\df+ pinecone.*` 查看函数说明和示例。对大型表建原生索引时，扩展会根据内存预算抽样训练，设置 `client_min_messages = debug1` 可查看各阶段的耗时。

### 0.16.0 的变化

若服务器无法预加载后台进程，表所有者可以定期调用 `pinecone.drain(tbl, max_steps)`，分批投递异步队列中的任务。调用者必须有权读取 `pinecone.secret`。队列已暂停或调用者受行安全策略约束时，投递会被拒绝。对于启用了 `FORCE ROW LEVEL SECURITY` 的表，即使是超级用户也不能投递。
