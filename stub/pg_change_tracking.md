## Usage

Sources:

- [README.md](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/README.md)
- [pg_change_tracking.control](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/pg_change_tracking.control)
- [pg_change_tracking--0.0.1.sql](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/pg_change_tracking--0.0.1.sql)
- [usage.md](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/docs/usage.md)
- [architecture.md](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/docs/architecture.md)
- [Makefile](https://github.com/mausimag/pg-change-tracking/blob/34706ea919bfea7bb55e895df623721fac97a5fa/Makefile)

`pg_change_tracking` is a PostgreSQL 18 prototype for incremental synchronization. A separate `pgct_consumer` process records changes from logical decoding. Use a test cluster with `wal_level = logical`, available replication slots and WAL senders. Restart after changing those startup settings. No library preload is needed.

Install as a superuser and register the table as its owner or a superuser. This example prepares a primary-key table and an explicit publication.

```sql
CREATE EXTENSION pg_change_tracking;
CREATE TABLE public.products (id integer PRIMARY KEY, name text);
SELECT change_tracking.enable('public.products');
CREATE PUBLICATION pgct_pub FOR TABLE public.products;
```

Finish selecting tables before bootstrap. Follow the usage guide to prepare an initial copy script. Run `pgct_consumer bootstrap` with that script, publication and persistent slot, then run `pgct_consumer stream` continuously. Monitor lag and retained WAL.

In a repeatable-read snapshot, read `change_tracking.current_version()` and call the generated `changes_<id>` function with the previous checkpoint. It returns at most one row per changed key, including deletes. If the checkpoint predates `change_tracking.min_valid_version`, perform a fresh full synchronization. Advance the checkpoint with the destination changes.
