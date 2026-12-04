## 用法

来源：


- [README.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/README.md)
- [extension/pg_topics.control](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/extension/pg_topics.control)
- [extension/Cargo.toml](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/extension/Cargo.toml)
- [extension/src/lib.rs](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/extension/src/lib.rs)
- [docs/configuration.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/docs/configuration.md)
- [docs/sql.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/docs/sql.md)
- [docs/operations.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/docs/operations.md)
- [pg_topics.sql](https://github.com/supatype/postgres/blob/v17.2.18/extensions/pg_topics/extension/sql/pg_topics.sql)

`pg_topics` 0.1.0 通过 SQL 函数与 Kafka 协议监听器，将 PostgreSQL 表用作 JSON 事件主题。所审阅的 Supatype 发行版明确支持 PostgreSQL 17。它要求共享预加载、服务器端 TLS 配置，以及由外部系统落实的故障切换隔离策略，并非完整的 Kafka 实现。

### 启用数据库

安装匹配 PostgreSQL 17 的库，将 `pg_topics` 加入 `shared_preload_libraries`，并配置 `pg_topics.databases`、TLS 证书和密钥以及 `pg_topics.advertised_host`。只有在确保旧主库无法在提升新主库后继续提供服务时，才能设置 `pg_topics.failover_is_fenced`。重启 PostgreSQL 后，由超级用户在各允许的数据库中创建不可迁移扩展，其模式为 `topic`。

```sql
CREATE EXTENSION pg_topics;
SELECT topic.create_topic('public.orders_q', band_count => 4);
SELECT topic.publish('public.orders_q', '{"order_id":1}', key => 'customer-42');
SELECT * FROM topic.fetch('public.orders_q', band => 0, from_offset => 0, max_rows => 500);
```

通过 SQL 发布的操作属于调用者的事务。band 对应 Kafka 分区。Kafka 客户端使用完整的 `schema.table_q` 名称、`SASL_SSL`、`PLAIN` 认证和 PostgreSQL 角色密码。应明确授予主题访问权限；Kafka 不会建立独立的授权数据库。

### 容量与投递

源码为每个配置的数据库注册五类后台进程：stamper、replicated stamper、partition、sync、listener，需相应预留 `max_worker_processes`。每个已认证的 Kafka 连接还占用一个 PostgreSQL 连接，因此应同时规划 `max_connections` 与 `pg_topics.max_clients`。可选同步进程维护当前状态表，普通 SQL 可读取主题历史。

修改确认行为前，应审阅主题持久性与复制配置。响应丢失后可能需要重试；幂等与非幂等生产者对重复消息的处理不同。PostgreSQL 备份恢复与外部隔离保证都是消息投递设计的一部分。

### 兼容边界

消息值必须能解析为 JSON；键是最多 40 个字符的 UTF-8 文本，表名必须以 `_q` 结尾。不支持 Kafka 事务。选择客户端或管理 API 时应查阅上游兼容表，并限制 SQL 读取批量、保留时间、连接数与数据库数量；项目中的吞吐示例是测试结果，不是容量保证。
