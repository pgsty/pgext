## 用法

来源：

- [README.md](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/README.md)
- [docs/USAGE.md](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/docs/USAGE.md)
- [crates/pgext/dogpaddle.control](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/crates/pgext/dogpaddle.control)
- [Cargo.toml](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/Cargo.toml)
- [crates/pgext/Cargo.toml](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/crates/pgext/Cargo.toml)
- [crates/pgext/src/lib.rs](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/crates/pgext/src/lib.rs)

`dogpaddle` 在 PostgreSQL 18 上利用逻辑解码增量维护查询结果。安装匹配的服务端文件，将 `dogpaddle` 加入 `shared_preload_libraries`，设置 `wal_level = logical` 并将 `dogpaddle.database` 指向测试数据库。重启后以超级用户连接该库。

```sql
CREATE EXTENSION dogpaddle;
CREATE TABLE public.orders (id bigint PRIMARY KEY, region text NOT NULL);
INSERT INTO public.orders VALUES (1, 'east'), (2, 'west');
SELECT dogpaddle.create_streaming_table('public.order_counts', $$
  SELECT region, count(*) AS orders FROM public.orders GROUP BY region
$$);
SELECT dogpaddle.wait_for_sync('public.order_counts', 5000);
```

创建过程异步进行。`wait_for_sync` 返回真后再读取 `public.order_counts`，返回假表示等待超时。源表应为带主键或设置了 `REPLICA IDENTITY FULL` 的永久表。监控 `dogpaddle.view_status`、复制槽滞后和剩余磁盘空间，消费停滞时可能积压 WAL。
