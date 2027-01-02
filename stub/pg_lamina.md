## Usage

Sources:

- [README.md](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/README.md)
- [pg_lamina.control](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/pg_lamina.control)
- [Cargo.toml](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/Cargo.toml)
- [sql/pg_lamina--0.5.2.sql](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/sql/pg_lamina--0.5.2.sql)
- [sql/pg_lamina--0.5.1--0.5.2.sql](https://github.com/justusepostgres/pg_lamina/blob/a3c9f42eeb4d39b3852ec2a51c46d2aac43e06a2/sql/pg_lamina--0.5.1--0.5.2.sql)

`pg_lamina` 0.5.2 stores columnar parts under `$PGDATA/pg_lamina/` and keeps the source heap. Use PostgreSQL 17–19 and a superuser in a test database. The extension restricts access to the `lamina` schema by default.

```sql
CREATE EXTENSION pg_lamina;
CREATE TABLE public.events_source (event_id bigint, amount double precision);
INSERT INTO public.events_source VALUES (1, 10), (2, 20);
BEGIN;
SELECT lamina.convert_table('public.events_source', 'events');
SELECT * FROM lamina.query('SELECT count(*) AS n FROM events');
COMMIT;
UPDATE public.events_source SET amount = 30 WHERE event_id = 1;
SELECT lamina.reconcile_table('events');
SELECT * FROM lamina.query('SELECT sum(amount) AS total FROM events');
```

Conversion is transactional. Check the row count before committing. Triggers record later changes. Insertions can be merged incrementally, while `UPDATE`, `DELETE` and `TRUNCATE` mark the copy for a rebuild. Budget disk space and I/O for both copies.

Run `lamina.reconcile_table()` before reading recent changes, or add `pg_lamina` to `shared_preload_libraries` and restart for background reconciliation. The default polling interval is 1,000 ms. A background refresh can lag behind writes.
