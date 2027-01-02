## 用法

来源：

- [README.md](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/README.md)
- [pg_ddlsync.control](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/pg_ddlsync.control)
- [pg_ddlsync--1.0.sql](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/pg_ddlsync--1.0.sql)
- [docs/operations.md](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/docs/operations.md)
- [docs/validation.md](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/docs/validation.md)
- [v2.0.0](https://github.com/wals5/pg_ddlsync/releases/tag/v2.0.0)

`pg_ddlsync` 在 PostgreSQL 19 上通过同一条逻辑复制流依次重放已注册表及其索引的受支持变更和行数据。发布端将 DDL 写入 `ddlsync.ddl_channel`，订阅端通过自定义表访问方法重放，业务表沿用原有存储方式。

### 准备两个节点

安装匹配的文件，将 `wal_level` 设为 `logical`、`track_activities` 设为 `on`，把 `pg_ddlsync` 追加到 `shared_preload_libraries`，重启两端。根据订阅与初始复制的需求配置复制槽、发送进程和工作进程。以超级用户身份在两端数据库中分别执行下列语句。

```sql
CREATE EXTENSION pg_ddlsync;
```

扩展会创建 `p_ddl` 发布。将它和业务发布放在同一个订阅中。扩展自动设置 `streaming = off`。复制角色需要登录、复制和数据库访问权限，初始复制还需表的读取权限。

在空的专用测试发布库中创建业务发布。

```sql
CREATE PUBLICATION p_biz FOR ALL TABLES;
```

在订阅端配置指向该发布库的 libpq 服务 `ddl_publisher`，在事务块外执行下列语句。订阅端成功连接并进入流式传输状态后再继续。

```sql
CREATE SUBSCRIPTION sub_demo
    CONNECTION 'service=ddl_publisher'
    PUBLICATION p_ddl, p_biz;
```

### 首次写入前注册

在发布端以超级用户身份执行以下语句，确保业务发布覆盖新表。

```sql
CREATE TABLE orders (id integer PRIMARY KEY);
SELECT ddlsync.register_table('orders');
BEGIN;
ALTER TABLE orders ADD COLUMN qty integer;
INSERT INTO orders VALUES (7, 3);
COMMIT;
```

重放完成后，在订阅端执行 `SELECT qty FROM orders WHERE id = 7` 应返回 `3`。对于已有数据的表，应先比对结构并完成原生初始同步。后续迁移可由表所有者执行。

### 升级到发行版 2.0.0

新版采用协议 2，无法重放旧协议事件。SQL 版本仍为 `1.0`，无需执行 `ALTER EXTENSION UPDATE`。从 1.x 升级前要暂停写入和迁移，等待事务结束，用旧版本逐跳排空复制队列，并在每个目标确认标记事务已到达。保存恢复点与基线后，禁用相关订阅，先停下游。为发布端、中继和订阅端安装相同版本，重启全部节点。恢复原有订阅，核对复制槽、注册状态和数据，再恢复业务。
