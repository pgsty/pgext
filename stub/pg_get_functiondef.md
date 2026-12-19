## Usage

Sources:

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [pg_get_functiondef.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/pg_get_functiondef/pg_get_functiondef.control)
- [pg_get_functiondef--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/pg_get_functiondef/pg_get_functiondef--1.0.sql)
- [pg_get_functiondef.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/pg_get_functiondef/sql/pg_get_functiondef.sql)

The extension adds overloads of `pg_get_functiondef` that can look up several function names or OIDs in one call. The text overload returns a name and its definition for each result.

IvorySQL 6.0 is based on PostgreSQL 19.0 and ships `pg_get_functiondef` at SQL version `1.0`. The PostgreSQL 18.7 package uses a snapshot of the IvorySQL 5.7 stable branch.

The following query uses the variadic text overload installed by the extension.

```sql
CREATE EXTENSION IF NOT EXISTS pg_get_functiondef;
SELECT * FROM pg_get_functiondef('char_length', 'substring');
```

For OIDs, the extension also installs `pg_get_functiondef(oid, VARIADIC oid[])`. The zero-argument overload reports an error asking for a name or OID. PostgreSQL already provides a single-OID function.
