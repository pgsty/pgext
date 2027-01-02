## Usage

Sources:

- [README.md](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/README.md)
- [pg_ddlsync.control](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/pg_ddlsync.control)
- [pg_ddlsync--1.0.sql](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/pg_ddlsync--1.0.sql)
- [docs/operations.md](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/docs/operations.md)
- [docs/validation.md](https://github.com/wals5/pg_ddlsync/blob/a10c015fbe2bb84eb636f8c4410b16a8c78db8a5/docs/validation.md)
- [v2.0.0](https://github.com/wals5/pg_ddlsync/releases/tag/v2.0.0)

`pg_ddlsync` replays supported changes to registered tables and indexes in the same logical replication stream as row changes on PostgreSQL 19. The publisher records DDL in `ddlsync.ddl_channel`. The subscriber replays it through a custom table access method while application tables keep their existing storage.

### Prepare both nodes

Install matching files, set `wal_level` to `logical` and `track_activities` to `on`, append `pg_ddlsync` to `shared_preload_libraries` and restart both servers. Size replication slots, senders and workers for the subscriptions and initial copies. As a superuser, run the following in each database.

```sql
CREATE EXTENSION pg_ddlsync;
```

The extension creates the `p_ddl` publication. Subscribe to it together with the business publication. The extension sets `streaming = off` automatically. The replication role needs login, replication and database access, plus read access for initial copies.

On a dedicated, empty test publisher, create the business publication.

```sql
CREATE PUBLICATION p_biz FOR ALL TABLES;
```

On the subscriber, configure the libpq service `ddl_publisher` to reach that publisher. Run the following statement outside a transaction. Wait for the subscriber to connect and enter streaming state before continuing.

```sql
CREATE SUBSCRIPTION sub_demo
    CONNECTION 'service=ddl_publisher'
    PUBLICATION p_ddl, p_biz;
```

### Register before the first insert

Run this on the publisher as a superuser. The business publication must cover the new table.

```sql
CREATE TABLE orders (id integer PRIMARY KEY);
SELECT ddlsync.register_table('orders');
BEGIN;
ALTER TABLE orders ADD COLUMN qty integer;
INSERT INTO orders VALUES (7, 3);
COMMIT;
```

After replay, `SELECT qty FROM orders WHERE id = 7` should return `3` on the subscriber. For populated tables, first compare the schemas and complete native initial synchronization. Table owners can perform subsequent migrations.

### Upgrade to distribution 2.0.0

Protocol 2 cannot replay queued events from protocol 1. The SQL version remains `1.0` and requires no `ALTER EXTENSION UPDATE`. Before leaving 1.x, pause writes and migrations, finish transactions and drain every hop using the old binaries. Verify a committed marker at each destination. Save a restore point and baseline, disable affected subscriptions and stop downstream nodes first. Install the same build on publishers, relays and subscribers and restart all nodes. Restore previously active subscriptions and verify slots, registrations and data before resuming writes.
