## Usage

Sources:

- [2.0.1 usage and configuration](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/README.md)
- [SQL control file](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/pgnodemx.control)
- [SQL functions and permissions](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/pgnodemx--2.0.sql)
- [Startup settings](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/pgnodemx.c)

`pgnodemx` exposes operating-system metrics to SQL on PostgreSQL 10 and later. Package 2.0.1 installs SQL version 2.0. The Linux metrics reflect the files and namespaces visible to the PostgreSQL server process.

### Enable and read metrics

Add `pgnodemx` to the existing `shared_preload_libraries` list and restart PostgreSQL. As a superuser, create the extension in each database where it will be used. Grant monitoring roles membership in `pg_monitor` only if they should be able to read host metrics.

```ini
shared_preload_libraries = 'pgnodemx'
```

```sql
CREATE EXTENSION pgnodemx;
SELECT cgroup_mode(), current_setting('pgnodemx.cgroup_enabled');
SELECT * FROM proc_loadavg();
SELECT * FROM proc_meminfo();
```

### cgroups and other data sources

On cgroup v2, the following queries show the controller paths, current memory use and per-key memory statistics. Check the mode before choosing files. Missing controller delegation can disable cgroup metrics while the other data sources remain usable.

```sql
SELECT controller, path FROM cgroup_path();
SELECT cgroup_scalar_bigint('memory.current');
SELECT * FROM cgroup_setof_kv('memory.stat');
```

- `proc_diskstats`, `proc_network_stats` and `proc_pid_stat` expose system and PostgreSQL process counters from `/proc`.
- `fsinfo` reports filesystem statistics. `envvar_text` reads an environment variable of the server process.
- `pgnodemx.containerized` normally uses automatic detection. `pgnodemx.cgrouproot` defaults to `/sys/fs/cgroup`. Kubernetes Downward API access uses `pgnodemx.kdapi_path` (default `/etc/podinfo`). If the directory is inaccessible, the extension disables that data source.
- Optional cgroup v2 subtree management is beta. It requires delegated controllers and `pgnodemx.subtree_enabled` at startup. `set_subtree` changes the calling backend's assignment and requires an explicit execute grant for ordinary roles.
