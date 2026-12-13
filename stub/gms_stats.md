## Usage

Sources:

- [gms_stats.control](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_stats/gms_stats.control)
- [gms_stats--1.1.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_stats/gms_stats--1.1.sql)
- [gms_stats.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/server/gms_stats.html)
- [License](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/License)
- [gms_stats--1.0--1.1.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_stats/gms_stats--1.0--1.1.sql)

`gms_stats` exposes statistics collection, export/import, restoration and locking interfaces for openGauss. The reviewed control selects SQL version 1.1. These interfaces depend on the openGauss kernel and are not a claim of upstream PostgreSQL support.

### Collect Statistics

After administrator installation, gather statistics for a table whose schema and privileges you control:

```sql
CREATE EXTENSION gms_stats;
CREATE SCHEMA stats_demo;
CREATE TABLE stats_demo.events(id integer, label text);
INSERT INTO stats_demo.events VALUES (1, 'first'), (2, 'second');
CALL gms_stats.gather_table_stats('stats_demo', 'events');
```

`gms_stats.gather_schema_stats`, `gms_stats.gather_database_stats` and `gms_stats.gather_index_stats` extend collection to wider scopes. A statistics table created by `gms_stats.create_stat_table` can hold exported data; the import/export family handles schemas, tables, columns and indexes.

### Administration and Limits

Set/delete interfaces replace optimizer statistics and can change query plans. Lock/unlock interfaces control collection for schemas, tables and partitions. History availability, retention, purge and restore functions manage the recorded statistics history. Export needed statistics and assess the scope before replacing or deleting them.

The compatibility signatures contain parameters that the documentation explicitly marks as unsupported, including several sampling, method and parallelism options. Do not assume Oracle behavior from the signature alone. Creating a statistics table requires CREATE permission in its schema; collection and changes remain subject to the kernel's object privileges. The extension uses the fixed `gms_stats` schema. With matching kernel files, the supplied 1.0-to-1.1 script is the documented SQL update path; inspect the changed interfaces before upgrading.
