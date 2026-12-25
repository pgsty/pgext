## Usage

Sources:

- [README.md](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/README.md)
- [loader/ppbl.control](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/loader/ppbl.control)
- [loader/ppbl--0.11.0.sql](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/loader/ppbl--0.11.0.sql)
- [docs/usage.md](https://github.com/kazu/pg_parallel_bulkload/blob/c874674aabd6f425ea63c1ebcc56595966013afc/docs/usage.md)

`pg_parallel_bulkload` 0.11.0 supplies the `ppbl` extension for PostgreSQL 19. It parallelizes input conversion, direct table writes and B-tree construction. This release runs independently of `pg_bulkload`. The older 0.8.0 release for PostgreSQL 18 requires that extension.

As a database administrator, use a disposable test table and a seekable Zstandard file containing two headerless CSV rows, `1,alpha` and `2,beta`. The absolute path must be readable by the server.

```sql
CREATE EXTENSION ppbl;
CREATE TABLE import_rows (id bigint PRIMARY KEY, label text NOT NULL);
SELECT count, parse_errors FROM ppbl.load(ARRAY[
  'INPUT=/srv/import/rows.csv.seek.zst', 'OUTPUT=import_rows',
  'TYPE=CSV', 'WRITER=DIRECT', 'PARALLEL_WORKERS=4'
]);
SELECT * FROM import_rows ORDER BY id;
```

Expect two rows and zero parse errors. `PARALLEL_WORKERS` controls load concurrency. Automatic recovery of interrupted loads is still under development. Verify the destination and indexes before retrying an interrupted load.
