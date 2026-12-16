## 用法

来源：

- [PGDG PG18 RPM 软件包](https://download.postgresql.org/pub/repos/yum/18/redhat/rhel-9.9-x86_64/)
- [PGSTY 3.7.1 RPM（PG19，EL9）](https://repo.pigsty.io/yum/pgsql/el9.x86_64/postgres-decoderbufs_19-3.7.1-1PGSTY.el9.x86_64.rpm)
- [Debezium decoderbufs 3.7.1.Final README](https://github.com/debezium/postgres-decoderbufs/blob/v3.7.1.Final/README.md)
- [输出插件控制文件](https://github.com/debezium/postgres-decoderbufs/blob/v3.7.1.Final/decoderbufs.control)
- [3.8.0.Beta1 README](https://github.com/debezium/postgres-decoderbufs/blob/v3.8.0.Beta1/README.md)
- [3.8.0.Beta1 control](https://github.com/debezium/postgres-decoderbufs/blob/v3.8.0.Beta1/decoderbufs.control)
- [PGDG packages](https://apt.postgresql.org/pub/repos/apt/pool/main/p/postgres-decoderbufs/)
- [Protocol Buffers 消息定义](https://github.com/debezium/postgres-decoderbufs/blob/v3.7.1.Final/proto/pg_logicaldec.proto)

`decoderbufs` 是 Debezium PostgreSQL 连接器使用的逻辑解码输出插件。它将 WAL 中的变更转换为 Protocol Buffers 消息，无需执行 `CREATE EXTENSION`。

### 配置 PostgreSQL

在 `postgresql.conf` 中启用插件和逻辑复制，按消费者数量调整 WAL 发送进程和复制槽的上限，然后重启 PostgreSQL。

```ini
shared_preload_libraries = 'decoderbufs'
wal_level = logical
max_wal_senders = 8
max_replication_slots = 4
```

复制用户还需要 `REPLICATION` 属性和匹配的 `pg_hba.conf` 规则。请按实际网络环境配置身份验证。

### 核心工作流程

创建一个输出插件为 `decoderbufs` 的逻辑槽：

```sql
SELECT *
FROM pg_create_logical_replication_slot('decoderbufs_demo', 'decoderbufs');
```

在 `psql` 中检查时，请向插件请求调试文本：

```sql
SELECT data
FROM pg_logical_slot_peek_changes(
  'decoderbufs_demo', NULL, NULL, 'debug-mode', '1'
);

SELECT data
FROM pg_logical_slot_get_changes(
  'decoderbufs_demo', NULL, NULL, 'debug-mode', '1'
);
```

`peek` 不改变已确认的位置；`get` 会将其向前推进。Debezium 正常运行时读取 `pg_logicaldec.proto` 定义的二进制消息。

### 关键对象和边界

- `decoderbufs` 是创建槽时传递的逻辑复制输出插件名称。
- `debug-mode = 1` 仅用于调试，输出可读文本。
- Protobuf 消息携带事务元数据、关系和列信息、操作类型、旧键以及带类型的值。
- 请为表设置合适的 `REPLICA IDENTITY`，以便 `UPDATE` 和 `DELETE` 事件包含足够的旧行信息。

消费者确认进度前，逻辑复制槽会保留 WAL。监控 `pg_replication_slots`，确认复制槽已废弃后再将其删除，防止磁盘耗尽。请使用对应版本的 Debezium 连接器测试表结构变更、复制标识、类型映射和大事务。

上游注明构建需要 PostgreSQL 9.6 及以上版本和 protobuf-c。3.7.1.Final 与 3.8.0.Beta1 的控制文件均为 0.1.0。截至 2026-12-16，PGDG 为 PostgreSQL 15–18 提供 3.8.0.Beta1 预发布版 RPM，为 15–19 提供同一预发布版的 DEB。PostgreSQL 19 的 PGSTY RPM 仍为 3.7.1。部署前请核对完整包版本及其与 Debezium 连接器的兼容性。
