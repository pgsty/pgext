## 用法

来源：

- [Upgrade SQL](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/sql/pgx_ulid--0.3.0--0.3.1.sql)

- [README.md](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/README.md)
- [pgx_ulid.control](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/pgx_ulid.control)
- [Cargo.toml](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/Cargo.toml)
- [LICENSE](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/LICENSE)

`pgx_ulid` 0.3.1 提供二进制 `ulid` 类型、生成器，以及与 `timestamp`、`uuid` 的双向类型转换。该标签使用 pgrx 0.20.1，提供 PostgreSQL 15–19 构建特性。control 文件确定了规范扩展名，尽管 README 中一个示例使用较短的名称 ulid。

### 生成与查询标识符

```sql
CREATE EXTENSION pgx_ulid;
SELECT gen_ulid();
CREATE TABLE users (
  id ulid NOT NULL DEFAULT gen_ulid() PRIMARY KEY,
  name text NOT NULL
);
ALTER TABLE users
ADD COLUMN created_at timestamp GENERATED ALWAYS AS (id::timestamp) STORED;
SELECT * FROM users
WHERE id BETWEEN '2023-09-15'::timestamp::ulid
            AND '2023-09-16'::timestamp::ulid;
```

安装需要超级用户。普通生成与类型转换无需预加载。时间戳转 ULID 会生成以时间戳为前缀、其余部分补零的值，应按应用查询选择合适的区间边界。

### 单调生成

仅单调生成器需要共享内存。保留其他预加载项，加入库并重启：

```ini
shared_preload_libraries = 'pgx_ulid'
```

```sql
SELECT gen_monotonic_ulid();
```

`gen_monotonic_ulid()` 通过共享内存与 LWLock 保存上次生成值，溢出时可能报错。它只在实例内生成，不保证跨集群顺序。安装其他版本二进制与迁移已有数据库是独立操作，修改 SQL 对象前应检查可用的扩展升级路径。

### 版本 0.3.1

本版新增从恰好 16 字节到 `ulid` 的隐式转换，长度不符时报错。生成器和 min/max 聚合现声明为并行安全，B-tree 操作符族启用索引去重。安装匹配文件并替换加载旧库的会话后，执行发行版提供的 SQL 升级；已预加载库的实例需要重启。

```sql
ALTER EXTENSION pgx_ulid UPDATE TO '0.3.1';
SELECT decode('0186cb6525d781da815c7e25a6bfe7db', 'hex')::ulid;
```

该标签包含 0.2.3 到 0.3.0、0.3.0 到 0.3.1 的升级脚本。更新旧数据库前，须确认已安装的软件包包含所需路径。
