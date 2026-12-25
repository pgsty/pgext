## 用法

来源：

- [README.md](https://github.com/HexaCluster/pg_dbms_job/blob/v2.2/README.md)
- [pg_dbms_job.control](https://github.com/HexaCluster/pg_dbms_job/blob/v2.2/pg_dbms_job.control)
- [sql/pg_dbms_job--2.2.0.sql](https://github.com/HexaCluster/pg_dbms_job/blob/v2.2/sql/pg_dbms_job--2.2.0.sql)
- [updates/pg_dbms_job--2.1.0--2.2.0.sql](https://github.com/HexaCluster/pg_dbms_job/blob/v2.2/updates/pg_dbms_job--2.1.0--2.2.0.sql)
- [ChangeLog](https://github.com/HexaCluster/pg_dbms_job/blob/v2.2/ChangeLog)

`pg_dbms_job` 2.2.0 通过类似 Oracle DBMS_JOB 的接口调度 SQL 与 PL/pgSQL 作业。上游文档要求 PostgreSQL 10 及以上版本。从 2.0 起，调度器改用 PostgreSQL 后台工作进程；旧的外部调度器命令不适用于本版。

### 启用调度器

安装匹配文件，保留其他必要的预加载项，并配置作业数据库和调度器角色：

```ini
shared_preload_libraries = 'pg_dbms_job'
pg_dbms_job.database = 'jobs'
pg_dbms_job.username = 'jobs_owner'
pg_dbms_job.job_queue_interval = 5
pg_dbms_job.job_queue_processes = 10
pg_dbms_job.naptime = 100
```

修改预加载设置后重启 PostgreSQL。在配置的数据库中，由超级用户安装固定且不可重定位的模式：

```sql
CREATE EXTENSION pg_dbms_job;
```

调度器角色必须拥有扩展表或具备超级用户权限，才能绕过其行级安全策略，并且必须能够通过 SET ROLE 切换为作业所有者。应为 libpq LISTEN/NOTIFY 连接配置认证，使用受保护的密码凭据，不宜广泛开放 trust。只向应用角色授予必要的模式、表与例程权限；安装 SQL 会撤销 PUBLIC 对作业接口的访问。

### 提交与检查作业

submit 入口是返回 bigint 作业 ID 的函数。作业文本会包装到 PL/pgSQL 块中，必须包含末尾分号。以下示例假定 public.accounts 表已经存在：

```sql
BEGIN;
SELECT dbms_job.submit(
  'ANALYZE public.accounts;',
  current_timestamp + interval '1 minute',
  'current_timestamp + ''1 day''::interval'
) AS job_id;
COMMIT;
SELECT * FROM dbms_job.all_jobs;
SELECT * FROM dbms_job.all_scheduler_job_run_details;
```

省略日期与间隔会请求在提交后立即异步执行。未来日期搭配 NULL 间隔会安排一次性作业。重复间隔是 SQL 文本，必须计算出未来时间戳。作业使用提交角色及保存的搜索路径运行，可见性受行级安全策略限制。提交成功不代表执行成功，应检查历史与失败记录。

### 管理作业

执行以下调用时，应使用实际返回的作业 ID：

```sql
CALL dbms_job.broken(12345, true);
CALL dbms_job.next_date(12345, current_timestamp + interval '1 hour');
CALL dbms_job.what(12345, 'ANALYZE public.accounts;');
CALL dbms_job.broken(12345, false);
CALL dbms_job.run(12345);
CALL dbms_job.remove(12345);
```

interval 与 change 过程可调整周期或多个作业属性。通知轮询使用以毫秒计的 naptime，后备队列轮询使用以秒计的 job_queue_interval。应结合 PostgreSQL 后台工作进程容量与负载配置 job_queue_processes。

### 升级到 2.2.0

作业及其间隔表达式均以作业所有者的身份执行。作业中禁止使用 `SET ROLE`、`RESET ROLE` 和 `SET SESSION AUTHORIZATION`。间隔表达式求值失败时，该作业会标为失效。安装匹配的库和 SQL 文件，重启 PostgreSQL，再在作业库中更新扩展。

```sql
ALTER EXTENSION pg_dbms_job UPDATE TO '2.2.0';
```

检查升级时列出的角色，收回它们在 `dbms_job` 模式表上不需要的 `TRIGGER`、`TRUNCATE` 和 `REFERENCES` 权限。重启后检查调度器状态，并验证典型作业。
