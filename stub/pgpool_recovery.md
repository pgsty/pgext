## Usage

Sources:

- [SQL control file](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-recovery/pgpool_recovery.control)
- [SQL functions in 1.4](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-recovery/pgpool_recovery--1.4.sql)
- [Installation and recovery database](https://github.com/pgpool/pgpool2/blob/V4_7_4/doc/src/sgml/installation.sgml)
- [Online recovery in Pgpool-II 4.7.4](https://github.com/pgpool/pgpool2/blob/V4_7_4/doc/src/sgml/online-recovery.sgml)
- [Recovery helper implementation](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-recovery/pgpool-recovery.c)

`pgpool_recovery` supplies the backend functions Pgpool-II calls during online recovery. Pgpool-II 4.7.4 ships SQL extension version 1.4.

### Install in the recovery database

Install the extension files on the backend hosts. As a superuser, connect to Pgpool-II's `recovery_database` (default `postgres`) on the primary and run the following. Make the functions available on each backend that can become primary.

```sql
CREATE EXTENSION pgpool_recovery;
SELECT extversion FROM pg_extension WHERE extname = 'pgpool_recovery';
```

### Recover a backend

With the target node detached and its PostgreSQL server stopped, an administrator starts recovery through `pcp_recovery_node`. Pgpool-II connects as `recovery_user`, a PostgreSQL superuser, and invokes `pgpool_recovery` to run the configured first-stage script from the primary's data directory. Its arguments include the target host and data directory. In the four-argument SQL overload, the fourth argument is the **primary** port.

Streaming replication skips `recovery_2nd_stage_command`. Native replication and snapshot isolation use that second stage. Pgpool-II subsequently calls `pgpool_remote_start` to start the recovered server, checks the connection, and attaches the node. Restrict write access to the scripts, which run as the PostgreSQL operating-system user.

`pgpool_pgctl` controls the local server through `pgpool.pg_ctl`. Its second argument is a stop mode. Use Pgpool-II node status or a connection check to verify availability.
