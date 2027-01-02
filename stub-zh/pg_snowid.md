## 用法

来源：

- [CHANGELOG.md](https://api.pgxn.org/src/pg_snowid/pg_snowid-3.5.0/CHANGELOG.md)
- [pg_snowid--3.4.5--3.5.0.sql](https://api.pgxn.org/src/pg_snowid/pg_snowid-3.5.0/sql/pg_snowid--3.4.5--3.5.0.sql)
- [README.md](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/README.md)
- [pg_snowid.control](https://api.pgxn.org/src/pg_snowid/pg_snowid-3.5.0/pg_snowid.control)
- [lib.rs](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/src/lib.rs)
- [generators.rs](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/src/generators.rs)
- [CHANGELOG.md](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/CHANGELOG.md)
- [pg_snowid--3.4.4--3.4.5.sql](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/sql/pg_snowid--3.4.4--3.4.5.sql)
- [Cargo.toml](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/Cargo.toml)

pg_snowid 在 PostgreSQL 中生成按时间排序的 64 位 Snowflake 类标识符及紧凑 Base62 表示。它在共享内存中维护各键对应的生成器，分布式部署中每个 PostgreSQL 实例都需要不同的节点 ID。

### 核心流程

把 `pg_snowid` 加入 `shared_preload_libraries`，重启 PostgreSQL，创建扩展，并在生成任何 ID 前设置节点：

```sql
CREATE EXTENSION pg_snowid;

SELECT snowid_set_node(5::smallint);

CREATE TABLE event (
  id bigint PRIMARY KEY DEFAULT snowid_generate(1::oid),
  payload jsonb NOT NULL
);

INSERT INTO event(payload) VALUES ('{"kind":"created"}');
SELECT id, snowid_get_timestamp(id) FROM event;
```

传给 `snowid_generate` 的生成器键是类似整数的 OID 值。应为每个 ID 域维护稳定且有记录的键；它只选择共享生成器状态，并不会编码进最终 ID。

### 重要对象

- `snowid_set_node` 要在任何生成器创建前设置 0 到 1023 的节点 ID；默认值为 1。
- `snowid_get_node` 返回当前节点 ID。
- `snowid_generate` 和 `snowid_generate_base62` 生成一个数值或 Base62 ID。
- `snowid_try_generate` 和 `snowid_try_generate_base62` 在需要推进逻辑时间时返回 NULL，其余情况下返回生成的 ID。
- `snowid_generate_batch` 和 `snowid_try_generate_batch` 一次最多保留 100,000 个 ID。
- `snowid_get_timestamp` 和 `snowid_get_timestamp_base62` 提取毫秒时间戳。
- `snowid_stats` 报告节点及生成器状态。

### 运维说明

在持续高负载下，普通生成函数会推进逻辑时间而不是等待，因此嵌入时间戳可能领先于墙上时钟。try 变体保持墙上时间语义，但可能返回 null 或短批次。节点 ID 不会自动推导；不同实例复用节点 ID 有碰撞风险，而且生成器一旦存在，更改节点需要重启 PostgreSQL。不同生成器键彼此独立，而键不在位布局中，因此在没有应用级测试及约束策略前，不要假设不同键之间全局唯一。

### 3.4.5 的生成器限制

PostgreSQL 18 和 19 的限制相同。无锁共享表在重启前最多容纳全服务器 1,024 个不同的键。请在 1 到 2,147,483,647 之间选择稳定的键。每次请求都分配新键可能耗尽槽位。时间戳是相对 UTC 2024 年 1 月 1 日零时的毫秒偏移量，比较实际时间前需先转换。

```sql
SELECT to_timestamp((snowid_get_timestamp(id) + 1704067200000) / 1000.0)
FROM event;
```

替换与服务端大版本对应的预加载库，重启后检查已安装的 SQL 升级路径。每次重启或故障切换后，应在首次写入前重新设置节点 ID。

### 3.5.0 的 CloudNativePG 支持

此版本新增 CloudNativePG 扩展镜像构建并记录镜像摘要。通过镜像部署时，先核对摘要和 PostgreSQL 主版本。还需配置 `shared_preload_libraries` 并分配唯一节点编号。
