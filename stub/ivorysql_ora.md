## Usage

Sources:

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [ivorysql_ora.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ivorysql_ora/ivorysql_ora.control)
- [README.md](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/README.md)
- [ivorysql_ora_merge_sqls](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ivorysql_ora/ivorysql_ora_merge_sqls)
- [initdb.c](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/src/bin/initdb/initdb.c)

The extension installs Oracle-compatible types, built-in functions and packages in `sys`. These include `NUMBER`, `VARCHAR2`, Oracle date and timestamp types, and packages such as `DBMS_OUTPUT`.

IvorySQL 6.0 is based on PostgreSQL 19.0 and ships `ivorysql_ora` at SQL version `1.1`. The PG18 package uses IvorySQL 5.6.

IvorySQL initializes the extension in the database template. To use Oracle sequence syntax in a session, switch parsers for that session.

```sql
CREATE EXTENSION IF NOT EXISTS ivorysql_ora;
CREATE SEQUENCE demo_seq;
SET ivorysql.compatible_mode = oracle;
SELECT demo_seq.nextval;
SET ivorysql.compatible_mode = pg;
```

The example returns 1 for a new sequence. Switching `ivorysql.compatible_mode` back to `pg` restores PostgreSQL syntax for subsequent statements. The parser setting belongs to the IvorySQL server.
