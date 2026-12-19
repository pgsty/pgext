## Usage

Sources:

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [plisql.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/src/pl/plisql/src/plisql.control)
- [plisql--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/src/pl/plisql/src/plisql--1.0.sql)
- [plisql_simple.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/src/pl/plisql/src/sql/plisql_simple.sql)
- [initdb.c](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/src/bin/initdb/initdb.c)

PL/iSQL is the IvorySQL procedural language for Oracle-style blocks, functions, procedures and packages. It supports exception handling, parameter modes and nested subprograms.

IvorySQL 6.0 is based on PostgreSQL 19.0 and ships `plisql` at SQL version `1.0`. The PostgreSQL 18.7 package uses a snapshot of the IvorySQL 5.7 stable branch.

IvorySQL initializes `plisql` in the template database. An anonymous block can select the language explicitly.

```sql
DO LANGUAGE plisql $$
BEGIN
    RAISE NOTICE 'PL/iSQL is ready';
END
$$;
```

Oracle-style function and package declarations use the Oracle parser. In an IvorySQL session select it with `SET ivorysql.compatible_mode = oracle`.
