## 用法

来源：

- [Kyber 0.2.0 使用指南](https://github.com/reylosql/kyber/blob/v0.2.0/extension/README.md)
- [扩展控制文件](https://github.com/reylosql/kyber/blob/v0.2.0/extension/kyber.control)
- [SQL 定义](https://github.com/reylosql/kyber/blob/v0.2.0/extension/sql/kyber--0.2.0.sql)

`kyber` 可以订阅 `SELECT` 查询结果。后台进程解码已提交的 WAL 变更，以订阅者的角色重新执行受影响的查询，再将结果变化发送给客户端。客户端据此更新本地数据，无需反复拉取完整的结果集。

### 配置服务器

在每个目标数据库中以超级用户身份安装扩展。安装脚本会创建 `kyber` 模式，如果同名模式已存在，安装就会失败。PostgreSQL 14–18 需要 `wal_level = logical`，修改后须重启。PostgreSQL 19 在默认的 `wal_level = replica` 下会在首次订阅时自动启用逻辑解码。实时查询无需预加载。如需预加载，将 `kyber` 加入 `shared_preload_libraries` 并重启。

每个有活跃订阅的数据库需要一个后台进程和一个临时逻辑复制槽。请在 `max_worker_processes` 和 `max_replication_slots` 中留出相应余量，并设置 `max_slot_wal_keep_size`，限制后台进程落后时保留的 WAL 量。

### 订阅一行数据

在新数据库中用 `psql` 的自动提交模式执行以下示例，单独使用通道 `821`。后台进程要等更新提交后才能报告变化。

```sql
CREATE EXTENSION kyber;
CREATE TABLE public.todos (id int PRIMARY KEY, title text);
INSERT INTO public.todos VALUES (1, 'before');

SELECT id, epoch
FROM kyber.subscribe(821, 'SELECT id, title FROM public.todos ORDER BY id')
\gset watch_

SELECT seq, body FROM kyber.next(821, 0, 10000, :watch_epoch)
WHERE sub = :watch_id
\gset first_
\echo :first_body

UPDATE public.todos SET title = 'after' WHERE id = 1;
SELECT seq, body FROM kyber.next(821, :first_seq, 10000, :watch_epoch)
WHERE sub = :watch_id;

SELECT kyber.unsubscribe(:watch_id);
```

首条消息的 `rows` 中包含标题 `before`，第二条消息的 `edits` 将标题改为 `after`。把已处理的最后一个 `seq` 传给 `kyber.next` 确认收取，并沿用 `kyber.subscribe` 返回的 `epoch`。示例中每次读取最多等待 10 秒。若客户端积压的消息已丢失，重新订阅即可获取新快照。

### 运行与维护

用 `kyber.server()` 检查工作进程和内存用量。查询临时表时，订阅可能返回 `error`。从 0.1.1 升级时，请安装新包并重启 PostgreSQL，再在各相关数据库中执行 `ALTER EXTENSION kyber UPDATE TO '0.2.0'`。PostgreSQL 会依次执行经过 0.1.2 的随包脚本，保留原有函数标识和权限。此版本仍处于测试阶段。
