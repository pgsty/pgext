## 用法

来源：

- [README.md](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/README.md)
- [pgflake.control](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake.control)
- [pgflake.c](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake.c)
- [pgflake--0.0.2.sql](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake--0.0.2.sql)
- [pgflake--0.0.1--0.0.2.sql](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake--0.0.1--0.0.2.sql)

`pgflake` 0.0.2 生成 64 位标识符，其中 41 位记录经过的毫秒数、10 位记录实例号、12 位记录序列号。本版通过共享内存协调不同会话。上游在 PostgreSQL 18 上测试了此版本。

将 `pgflake` 追加到 `shared_preload_libraries` 后重启服务器。所有生成器的 `pgflake.start_epoch` 需采用相同的 Unix 毫秒值。为各生成器分配不同的 `pgflake.instance_id`，同一生成器的各会话须使用相同配置。以超级用户安装。

```sql
CREATE EXTENSION pgflake;
CREATE TABLE events (id bigint PRIMARY KEY DEFAULT pgflake_generate());
INSERT INTO events DEFAULT VALUES
RETURNING id, pgflake_extract_time(id), pgflake_extract_instance(id),
          pgflake_extract_sequence(id);
```

从 0.0.1 升级时安装新文件，配置预加载并重启，然后在各数据库执行 `ALTER EXTENSION pgflake UPDATE TO '0.0.2'`。时钟回拨后生成器会拒绝发号，直至时间追平。重启会重置共享状态，请同步时钟并保留唯一约束。
