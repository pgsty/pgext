## Usage

Sources:

- [README.md](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/README.md)
- [docs/USAGE.md](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/docs/USAGE.md)
- [crates/pgext/dogpaddle.control](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/crates/pgext/dogpaddle.control)
- [Cargo.toml](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/Cargo.toml)
- [crates/pgext/Cargo.toml](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/crates/pgext/Cargo.toml)
- [crates/pgext/src/lib.rs](https://github.com/frelion/dogpaddle/blob/b229b70da816c1dd9abda34073fecd529140f0e8/crates/pgext/src/lib.rs)

`dogpaddle` maintains query results incrementally from logical decoding on PostgreSQL 18. Install the matching server files, append `dogpaddle` to `shared_preload_libraries`, set `wal_level = logical` and point `dogpaddle.database` at the test database. Restart, then connect there as a superuser.

```sql
CREATE EXTENSION dogpaddle;
CREATE TABLE public.orders (id bigint PRIMARY KEY, region text NOT NULL);
INSERT INTO public.orders VALUES (1, 'east'), (2, 'west');
SELECT dogpaddle.create_streaming_table('public.order_counts', $$
  SELECT region, count(*) AS orders FROM public.orders GROUP BY region
$$);
SELECT dogpaddle.wait_for_sync('public.order_counts', 5000);
```

Creation runs asynchronously. Read `public.order_counts` after `wait_for_sync` returns true. A false result means the wait timed out. Use permanent source tables with a primary key or `REPLICA IDENTITY FULL`. Monitor `dogpaddle.view_status`, replication slot lag and available disk space. A stalled consumer can retain WAL.
