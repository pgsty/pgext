## Usage

Sources:

- [VERSION](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/VERSION)
- [ytpgc/README.md](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/ytpgc/README.md)
- [yt-core/README.md](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/yt-core/README.md)
- [ytpgc/yt_cluster.control.in](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/ytpgc/yt_cluster.control.in)
- [ytpgc/yt_cluster--1.21.sql](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/ytpgc/yt_cluster--1.21.sql)
- [ytpgc/Makefile](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/ytpgc/Makefile)
- [ytpgc/pg-versions.txt](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/ytpgc/pg-versions.txt)
- [ytpgc/src/yt_cluster.c](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/ytpgc/src/yt_cluster.c)
- [LICENSE](https://github.com/DBinvent/yt-cluster-lite/blob/v1.21.13/LICENSE)

`yt_cluster` is the C extension in YT Cluster lite. Release 1.21.13 keeps the SQL extension version at 1.21. It sends selected row changes to a companion YT node over a Unix socket and coordinates transaction completion. Upstream provides PostgreSQL 14–19 build targets. A working node and cluster configuration are required for synchronization.

### Enable and Select a Table

Install the matching library and use superuser privileges to create the extension. For transaction hooks in every backend, add the library to the existing preload setting and restart PostgreSQL:

```ini
shared_preload_libraries = 'yt_cluster'
```

After configuring and authorizing the companion node, a minimal database workflow is:

```sql
CREATE EXTENSION yt_cluster;
SELECT yt_info();
CREATE TABLE public.sync_demo (id bigint PRIMARY KEY, value text);
SELECT yt_setup('public.sync_demo');
```

`yt_setup` registers the table and installs its row-capture trigger. A primary key and matching table/configuration on the participating nodes matter. Cluster routing rules and local registrations independently control what is synchronized; registering a new table does not backfill its previous rows.

### Objects and Transaction Behavior

`yt_config` stores configuration. `yt_synchronize` is the row trigger; `yt_info`, `yt_merge` and `yt_complete` expose node information, synchronization and completion. Cluster locks use `yt_advisory_lock`, `yt_try_advisory_lock`, `yt_advisory_unlock` and `yt_advisory_xact_lock`. `yt_create_sequence`, `yt_nextval` and `yt_cluster_sequences` manage cluster sequences and column defaults.

`yt_cluster.auto_complete` defaults to on. `yt_cluster.sync_delay_ms` defaults to zero. `yt_cluster.delta` defaults to off: enable it only for statements whose changes can safely be recomputed as deltas after a conflict. A plain replacement update must not be blindly retried. `SET yt.node = 'local'` bypasses cluster behavior for the session.

Client two-phase transactions require the node to retain the corresponding cluster transaction. If it has lost that transaction, a requested prepared commit can become a rollback; if the node is unreachable, completion is refused. Handle the documented transaction errors explicitly. SQL installation alone does not establish cluster availability or authentication.

### Maintenance

For the optional LLM integration, put `serve_llm` and `llm_host` in configuration module `l` (lowercase L). The node rejects those keys in the former module `C`. The 1.21.13 installation script grants `yt_llm_query` to the cluster-wide `NOLOGIN` role `yt_llm_mcp`. Review membership before allowing a user to submit drafts that specify an MCP endpoint.

The extension is not relocatable. Keep libraries and the companion node available on restore and failover environments. Use the upstream `ytctl --batch` upgrade path for existing installations: it coordinates restart and SQL update, including the configuration-key migration. A bare `ALTER EXTENSION yt_cluster UPDATE` can leave older table shapes or incompatible objects in place with warnings. Review those warnings and synchronization state before resuming writes.
