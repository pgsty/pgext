## Usage

Sources:

- [README.md](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/README.md)
- [bpath_pg.control](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/bpath_pg.control)
- [bpath_pg--0.2.0.sql](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/sql/bpath_pg--0.2.0.sql)
- [bpath_pg.c](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/src/bpath_pg.c)
- [Makefile](https://github.com/danalec/bpath-pg/blob/41f7345354377c7edd8db6f1978a348d1b5ed674/Makefile)

`bpath_pg` runs routing algorithms over an edge query on PostgreSQL 15–18. Install the C library for the server major and create the extension as a superuser. No preloading or restart is required. The following directed graph has a cheaper route through node 2.

```sql
CREATE EXTENSION bpath_pg;
CREATE TEMP TABLE roads (id bigint, source bigint, target bigint, cost float8);
INSERT INTO roads VALUES (1, 1, 2, 2), (2, 2, 3, 3), (3, 1, 3, 9);
SELECT seq, node, edge, cost, agg_cost
FROM bpath_dijkstra('SELECT id, source, target, cost FROM roads', 1, 3, true)
ORDER BY seq;
```

The path from 1 to 3 costs 5. Set `directed` to choose how edges are traversed. Supply a `reverse_cost` column for asymmetric costs. The first argument executes SQL in the database. Keep the query under application control and grant the caller read access to the edge data.
