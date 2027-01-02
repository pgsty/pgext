## 用法

来源：

- [README.md](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/README.md)
- [pg_lamina.control](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/pg_lamina.control)
- [Cargo.toml](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/Cargo.toml)
- [sql/pg_lamina--0.5.2.sql](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/sql/pg_lamina--0.5.2.sql)
- [sql/pg_lamina--0.5.1--0.5.2.sql](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/sql/pg_lamina--0.5.1--0.5.2.sql)

`pg_lamina` 0.5.2 将列式数据分片存放在 `$PGDATA/pg_lamina/` 下，同时保留源堆表。请在 PostgreSQL 17–19 的测试库中以超级用户执行。扩展默认限制对 `lamina` 模式的访问。

```sql
CREATE EXTENSION pg_lamina;
CREATE TABLE public.events_source (event_id bigint, amount double precision);
INSERT INTO public.events_source VALUES (1, 10), (2, 20);
BEGIN;
SELECT lamina.convert_table('public.events_source', 'events');
SELECT * FROM lamina.query('SELECT count(*) AS n FROM events');
COMMIT;
UPDATE public.events_source SET amount = 30 WHERE event_id = 1;
SELECT lamina.reconcile_table('events');
SELECT * FROM lamina.query('SELECT sum(amount) AS total FROM events');
```

转换在事务内完成，提交前应核对行数。触发器记录后续变更。插入的行可以增量合并，`UPDATE`、`DELETE` 和 `TRUNCATE` 会将副本标记为需要重建。应为两份数据预留磁盘空间和 I/O。

读取最近的变更前执行 `lamina.reconcile_table()`。也可以把 `pg_lamina` 加入 `shared_preload_libraries` 并重启，启用后台同步。默认轮询间隔为 1,000 毫秒，后台同步可能落后于写入。
