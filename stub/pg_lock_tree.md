## Usage

Sources:

- [Changelog](https://api.pgxn.org/src/pg_lock_tree/pg_lock_tree-1.5.3/CHANGELOG.md)
- [pg_lock_tree--1.5.2--1.5.3.sql](https://api.pgxn.org/src/pg_lock_tree/pg_lock_tree-1.5.3/pg_lock_tree--1.5.2--1.5.3.sql)
- [README](https://api.pgxn.org/src/pg_lock_tree/pg_lock_tree-1.5.3/README.md)
- [Control](https://api.pgxn.org/src/pg_lock_tree/pg_lock_tree-1.5.3/pg_lock_tree.control)
- [Install and grants](https://api.pgxn.org/src/pg_lock_tree/pg_lock_tree-1.5.3/INSTALL.md)
- [Install SQL](https://api.pgxn.org/src/pg_lock_tree/pg_lock_tree-1.5.3/pg_lock_tree--1.5.3.sql)

`pg_lock_tree` 1.5.3 is a pure SQL extension for readable lock-wait trees and root blockers. Upstream tests PostgreSQL 14–19. A superuser installs it; no library, preload or restart is required.

### Inspect a Queue

```sql
CREATE EXTENSION pg_lock_tree;
SELECT * FROM lock_tree_text();
SELECT * FROM lock_tree_roots();
SELECT command FROM lock_tree_command();
```

The command helper returns SQL for review and executes none of it. Do not feed its complete output into an automatic execution command. Prepared transactions can block sessions without a live backend to terminate. The wide and summary readers help with large queues; sampled history and NOTIFY alerts are optional.

### Grants and Maintenance

Monitoring requires both the extension's object/function grants and pg_read_all_stats; pg_monitor alone is insufficient. History readers need their additional grants. Schedule sampling, alerts, retention and archive maintenance outside PostgreSQL's extension; there is no built-in worker. Query text in history may contain sensitive literals. Review the supplied upgrade SQL and installation grant matrix before replacing an existing installation.

### Upgrade to 1.5.3

Version 1.5.3 keeps indirect waiters in the same blocking chain when the root is a prepared transaction. Retention functions now reject a null or negative `older_than` with SQLSTATE `22023`. After installing the new files, run `ALTER EXTENSION pg_lock_tree UPDATE TO '1.5.3'`.
