## Usage

Sources:

- [README.md](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/README.md)
- [datalake_fdw.control](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/datalake_fdw.control)
- [datalake_fdw--1.0.sql](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/datalake_fdw--1.0.sql)
- [pg_iceberg_extensible.c](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/src/am_iceberg/pg_iceberg_extensible.c)
- [stub_engine.c](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/src/meta/engine_stub/stub_engine.c)
- [iceberg_am_ddl.sql](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/test/automation/sqlrepo/smoke/iceberg_am/sql/iceberg_am_ddl.sql)

`datalake_fdw` 1.0 is a Cloudberry development prototype for Iceberg table storage. It installs the iceberg table access method and separate catalog/volume foreign-data wrappers. The reviewed revision still uses a stub metadata engine: creating catalog bindings does not establish working access to a remote Iceberg catalog. Treat it as a preview for development, not a production data-lake reader.

### Enablement and Objects

Use the matching Cloudberry kernel and libraries. The module explicitly requires `datalake_fdw` in shared preload settings and a server restart; ordinary PostgreSQL portability is not established.

```sql
CREATE EXTENSION datalake_fdw;
SELECT amname FROM pg_am WHERE amname = 'iceberg';
SELECT fdwname FROM pg_foreign_data_wrapper
WHERE fdwname IN ('iceberg_catalog_fdw', 'iceberg_volume_fdw');
```

A catalog server uses `iceberg_catalog_fdw` with a catalog type and URI. A volume server uses `iceberg_volume_fdw` and a base path. Table definitions use `USING iceberg` with catalog and volume options; the supplied regression examples exercise this DDL against fake catalog endpoints. They are not evidence of remote query support.

### Storage and Operational Limits

Volume locations support file or S3 schemes. A file path must identify the same shared directory on every segment host. S3 requires an appropriately built AWS SDK; a build without it rejects S3 locations. Credentials come from the current-user mapping, then a PUBLIC mapping, then the host credential chain. Restrict server access and mappings, and do not put credentials in table definitions.

The source includes separate development/test modules; they are not runtime dependencies of this catalog entry. The metadata stub cannot load a real table's metadata. Validate the eventual catalog implementation, distributed behavior, failure recovery and drop/purge semantics before trusting data to it. Abandoned multipart uploads require an object-store cleanup policy. The project code uses Apache-2.0.
