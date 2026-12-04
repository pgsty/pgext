## 用法

来源：

- [官方源码 1](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/README.md)
- [官方源码 2](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/Cargo.toml)
- [官方源码 3](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/pg_later.control)
- [官方源码 4](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/api.rs)
- [官方源码 5](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/bgw.rs)
- [官方源码 6](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/guc.rs)
- [官方源码 7](https://api.pgxn.org/src/pg_later/pg_later-0.5.0/src/util.rs)

`pg_later` 0.5.0 通过 `pgmq` 队列异步执行 SQL，并返回任务 ID，供稍后获取结果。0.5.0 源码提供 PostgreSQL 15–19 的构建特性，较早版本还支持过更旧的主版本。

### 配置

该库要求加入 `shared_preload_libraries` 并重启 PostgreSQL。已有预加载列表时追加 `pg_later`。必须明确配置后台进程的数据库连接：依次选择 `pglater.host`、`PGLATER_SOCKET_URL`、`DATABASE_URL`。套接字配置使用 URL 查询参数指定主机、端口、用户与数据库。

```ini
shared_preload_libraries = 'pg_later'
pglater.host = 'postgresql:///?host=/tmp&port=5432&user=pglater_worker&dbname=app'
```

应单独创建后台角色并配置认证，仅授予队列及待执行语句所需的权限。任务使用该连接的身份执行，而非提交会话的角色。创建扩展需要超级用户，且必须能够安装 `pgmq`。请在后台连接指定的数据库中初始化队列。

### 快速开始

初始化扩展后端：

```sql
CREATE EXTENSION pg_later CASCADE;
SELECT pglater.init();
```

立即执行一条 SQL 查询：

```sql
SELECT pglater.exec(
  'SELECT * FROM pg_available_extensions ORDER BY name LIMIT 2'
) AS job_id;
```

```text
 job_id
--------
     1
```

稍后通过任务 ID 获取结果：

```sql
SELECT pglater.fetch_results(1);
```

```json
{
  "query": "select * from pg_available_extensions order by name limit 2",
  "job_id": 1,
  "result": [
    {
      "name": "adminpack",
      "comment": "administrative functions for PostgreSQL",
      "default_version": "2.1",
      "installed_version": null
    },
    {
      "name": "amcheck",
      "comment": "functions for verifying relation integrity",
      "default_version": "1.3",
      "installed_version": null
    }
  ],
  "status": "success"
}
```


### API 与运行边界

- `pglater.exec(query, delay, validate)` 返回队列消息 ID。延迟默认为零秒，验证默认开启；验证只检查语法解析，不检查授权或语句安全性。
- `pglater.fetch_results(job_id)` 在结果存在时返回 JSON，尚无结果时返回 NULL；应检查结果状态以区分成功与失败的任务。
- `pglater.init` 创建任务与结果队列。后台进程会归档已处理任务，包括报告查询失败的任务；这不等于自动重试 SQL。
- 任务 SQL 会写入日志，结果行会整体转换为 JSON。应限制队列访问，避免在提交语句中放入密钥。该后台 API 不保留调用者的事务或会话状态。
