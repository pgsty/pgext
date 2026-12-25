## 用法

来源：

- [README.md](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/README.md)
- [bpath_pg.control](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/bpath_pg.control)
- [bpath_pg--0.2.0.sql](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/sql/bpath_pg--0.2.0.sql)
- [bpath_pg.c](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/src/bpath_pg.c)
- [Makefile](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/Makefile)

`bpath_pg` 在 PostgreSQL 15–18 上直接使用查询返回的边执行路径计算。安装与服务器大版本对应的 C 库后，以超级用户创建扩展，无需预加载或重启。以下有向图中经过节点 2 的路线成本更低。

```sql
CREATE EXTENSION bpath_pg;
CREATE TEMP TABLE roads (id bigint, source bigint, target bigint, cost float8);
INSERT INTO roads VALUES (1, 1, 2, 2), (2, 2, 3, 3), (3, 1, 3, 9);
SELECT seq, node, edge, cost, agg_cost
FROM bpath_dijkstra('SELECT id, source, target, cost FROM roads', 1, 3, true)
ORDER BY seq;
```

从 1 到 3 的最短路径成本为 5。用 `directed` 控制通行方向，双向成本不同时可提供 `reverse_cost` 列。第一个参数会作为 SQL 在数据库中执行。请由应用控制查询文本，并确保调用者能读取边数据。
