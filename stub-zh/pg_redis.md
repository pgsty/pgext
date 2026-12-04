## 用法

来源：


- [README.md](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/README.md)
- [Cargo.toml](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/Cargo.toml)
- [pg_redis.control](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/pg_redis.control)
- [src/lib.rs](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/src/lib.rs)
- [sql/schema.sql](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/sql/schema.sql)
- [sql/views.sql](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/sql/views.sql)
- [docs/installation.md](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/docs/installation.md)
- [docs/configuration.md](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/docs/configuration.md)
- [docs/STORAGE.md](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/docs/STORAGE.md)
- [docs/operations.md](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/docs/operations.md)
- [docs/command-coverage.md](https://github.com/filipecabaco/pg_redis/blob/a8abbc98f7c5137adc7ff1dfcbe999cf13790323/docs/command-coverage.md)

`pg_redis` 提供 Redis 协议监听器，使用 PostgreSQL 共享内存和写入 WAL 的表存储数据。所审阅的未发布源码使用 Cargo 版本 0.0.0，支持 PostgreSQL 15–18。扩展 SQL 由 pgrx 声明及附带的模式、视图文件生成；该源码版本不代表已发布的稳定版。

### 启用监听器

安装匹配的库，保留其他预加载项并指定数据库。在 `max_worker_processes` 中预留工作进程槽，默认进程池包含四个工作进程。先重启 PostgreSQL，再由超级用户在配置指定的数据库中创建扩展。

```ini
shared_preload_libraries = 'pg_redis'
redis.database = 'postgres'
redis.listen_address = '127.0.0.1'
```

```sql
CREATE EXTENSION pg_redis;
SELECT * FROM redis.policies();
SELECT redis.worker_count();
```

扩展不可迁移模式，会创建 `redis` 模式，默认监听端口为 6379。Redis 逻辑数据库 0–15 均位于 `redis.database` 指定的同一个 PostgreSQL 数据库内。

```sh
redis-cli -h 127.0.0.1 -p 6379 -n 8 SET example hello
redis-cli -h 127.0.0.1 -p 6379 -n 8 GET example
```

### 存储与 SQL 访问

默认策略将逻辑数据库 0–7 放入内存，将 8–15 放入持久表。内存数据在重启后丢失，除非通过文档规定的快照机制恢复；快照并不覆盖所有内存数据库的同一个全局时点。持久数据参与 PostgreSQL WAL、复制和备份。appendfsync 策略默认为 always，放宽后可能在崩溃时丢失刚刚确认的写入。

使用 `redis.set_policy` 在存储模式间迁移数据库前，应先检查当前策略。`redis.strings`、`redis.hashes` 和 `redis.lists` 等 SQL 视图提供数据和过期信息，底层表格式属于实现细节。`redis.add_workers` 与 `redis.remove_workers` 可在配置容量内调整进程池。依赖 Redis 兼容性前应核对命令覆盖表。

### 认证与升级

Redis 监听器不使用 PostgreSQL 客户端认证或 `pg_hba.conf`，命令以工作进程权限执行。只有明确配置 Redis 密码/ACL 和网络访问后才应扩大监听范围，否则保持回环地址。未设置密码时，默认用户允许无密码访问。ACL 文件不在 pg_dump 范围内，需要单独保护和备份。

该修订没有版本化扩展升级脚本。源码模式变化时，已有数据需要经过审核的原地模式迁移。恢复包含该扩展的转储前，服务器必须已预加载对应库。不能将文档中示意的未来发行镜像或安装器版本视为已核实的发行物。
