## Usage

Sources:

- [pgq_node 3.5.1](https://github.com/pgq/pgq-node/releases/tag/v3.5.1)
- [Upstream README](https://github.com/pgq/pgq-node/blob/v3.5.1/README.rst)
- [Extension control file](https://github.com/pgq/pgq-node/blob/v3.5.1/pgq_node.control)
- [Installation SQL](https://github.com/pgq/pgq-node/blob/v3.5.1/structure/install.sql)
- [Node tables](https://github.com/pgq/pgq-node/blob/v3.5.1/structure/tables.sql)
- [Node information function](https://github.com/pgq/pgq-node/blob/v3.5.1/functions/pgq_node.get_node_info.sql)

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

The control file fixes the installation schema at `pg_catalog`. The node tables and functions live in the `pgq_node` schema. PgQ core and node support have independent releases. The packages specify a dependency on `pgq` with no core release number.

Version 3.5.1 sets `search_path` in `SECURITY DEFINER` functions. As of 2026-12-16, PGSTY supplies RPM 3.5.1 on EL9 and EL10 for PostgreSQL 15–19. EL8 RPMs for PostgreSQL 15–18 and PGDG DEBs for PostgreSQL 15–19 remain at 3.5. Check the installed versions of both extensions and the distributor’s revision notes before assuming the fix is present.

### Upgrade from 3.5 to 3.5.1

To upgrade from `3.5`, install the `3.5.1` package for your PostgreSQL major version. Then update each database where the extension is installed. Skip this step on systems that still supply 3.5. Updating `pgq` leaves `pgq_node` at its installed version.

```sql
ALTER EXTENSION pgq_node UPDATE TO '3.5.1';
SELECT extversion FROM pg_extension WHERE extname = 'pgq_node';
```
