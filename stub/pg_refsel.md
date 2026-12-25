## Usage

Sources:

- [README.md](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/README.md)
- [pg_refsel.control](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/pg_refsel.control)
- [pg_refsel--0.1.sql](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/pg_refsel--0.1.sql)
- [pg_refsel.c](https://github.com/danolivo/pg_refsel/blob/8992c8c15bed1698c70aae2f34a6df76bfc954c4/pg_refsel.c)

`pg_refsel` estimates joins between 1C reference columns and indexed target IDs on PostgreSQL 18. It recognizes naming conventions such as `_idrref` and treats 16 zero bytes as an empty reference. The estimates depend on column statistics.

Load the library before planning. For a test session use the following as a superuser in a dedicated database. Attaching an estimator changes the operator for the database. This example rolls the change back.

```sql
LOAD 'pg_refsel';
CREATE EXTENSION pg_refsel;
BEGIN;
SELECT refsel_attach('=(bytea,bytea)');
SELECT * FROM refsel_operator;
SELECT refsel_detach_all();
ROLLBACK;
```

For new sessions use `session_preload_libraries`, or include the library in `shared_preload_libraries` and restart. Compare representative plans before keeping the change. Enabling `with_restrict` can prevent extended statistics from applying to byte-array equality. Run `refsel_detach_all()` before dropping the extension. Reattach after restoring a dump.
