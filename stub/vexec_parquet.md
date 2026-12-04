## Usage

Sources:

- [modules/vexec_parquet/README.md](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/README.md)
- [modules/vexec_parquet/vexec_parquet.control](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/vexec_parquet.control)
- [modules/vexec_parquet/vexec_parquet--1.0.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/vexec_parquet--1.0.sql)
- [modules/vexec_parquet/vexec_parquet--1.0--1.1.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/vexec_parquet--1.0--1.1.sql)
- [modules/vexec_parquet/Makefile](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_parquet/Makefile)

`vexec_parquet` 1.1, included in pg_vexec0.0.7, is a PostgreSQL19 table access method using Apache Arrow C++26 to read and write Parquet on local storage or S3. Its Parquet files are outside PostgreSQL WAL, which is a central recovery limitation.

### Create a Table

Preload the library and restart; also preload vexec when using its batch executor. A superuser creates the nonrelocatable SQL extension:

```ini
shared_preload_libraries = 'vexec,vexec_parquet'
```

```sql
CREATE EXTENSION vexec_parquet;
CREATE TABLE parquet_events (id bigint, kind text)
  USING vexec_parquet WITH (codec = 'zstd', row_group_rows = 131072);
INSERT INTO parquet_events VALUES (1, 'created');
SELECT * FROM parquet_events;
SELECT * FROM vexec_parquet.files('parquet_events'::regclass);
```

A table without a location option owns writable files. The `location` option instead exposes existing files as a read-only table; supply columns matching the file schema. `vexec_parquet.columns()` and `vexec_parquet.column_list()` inspect that schema. `storage` selects a root for owned files, while `codec` and `row_group_rows` control new file layout.

### Privileges and Recovery

External locations require pg_read_server_files privileges; custom storage roots require pg_write_server_files. Sensitive file helpers are revoked from PUBLIC. S3 credentials belong in administrator settings or the SDK credential chain; credentials inside URIs are rejected. The optional vexec integration is not a control-file dependency.

Owned-file rows are tracked through MVCC catalogs, but the files themselves do not appear on a standby, through logical decoding, in PITR beyond a base backup, or after pg_upgrade. Use the documented dump/restore migration path and preserve external data independently. Matching binaries and storage access are needed on restore targets.

There is no compaction of deleted rows within files. VACUUM reclaims eligible metadata/files; VACUUM FULL or CLUSTER rewrites the table. Concurrent index creation/reindexing is refused. External-file tables reject writes, indexes and partitioning. Use query-form COPY for their export. PostgreSQL relation-size functions do not measure the external Parquet bytes.
