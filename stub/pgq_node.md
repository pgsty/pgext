## Usage

Sources:

- [Upstream README](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/README.rst)
- [Extension control file](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/pgq_node.control)
- [Installation SQL](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/structure/install.sql)
- [Node tables](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/structure/tables.sql)
- [Node information function](https://github.com/pgq/pgq-node/blob/f06df0f82f026b4067e2d0252dd02ff60f193c2a/functions/pgq_node.get_node_info.sql)

`pgq_node` coordinates cascaded PgQ queues. The `pgq` extension manages queues, events and consumers. `pgq_node` records root, branch and leaf nodes, their providers, and the tick through which each subscriber has processed events.

### Install and inspect a node

Install both packages for the same PostgreSQL major. A superuser can enable both extensions with `CASCADE`. For a configured queue such as `orders`, query its node type, upstream provider and watermark.

```sql
CREATE EXTENSION pgq_node CASCADE;

SELECT extname, extversion FROM pg_extension
WHERE extname IN ('pgq', 'pgq_node');

SELECT node_name, node_type, provider_node, global_watermark
FROM pgq_node.get_node_info('orders');
```

The control file fixes the installation schema at `pg_catalog`. The node tables and functions live in the `pgq_node` schema. PgQ core and node support have independent releases. The packages specify a dependency on `pgq` with no core release number. Node 3.5 was tested with core 3.5, 3.5.1 and 3.5.2. The packaged PostgreSQL range is 15–19.
