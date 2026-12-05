## Usage

Sources:

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [ora_btree_gist.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gist/ora_btree_gist.control)
- [ora_btree_gist--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gist/ora_btree_gist--1.0.sql)
- [number.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gist/sql/number.sql)

The extension adds GiST operator classes for IvorySQL types, including `sys.number`. The number operator class supports range and equality predicates. A GiST index can also use it alongside another type in an exclusion constraint.

IvorySQL 6.0 is based on PostgreSQL 19.0 and ships `ora_btree_gist` at SQL version `1.0`. The PG18 package uses IvorySQL 5.6.

Install `ivorysql_ora` in the database first. This example indexes a numeric column with `sys.gist_number_ops`.

```sql
CREATE EXTENSION IF NOT EXISTS ora_btree_gist;
CREATE TEMP TABLE gist_amounts (amount sys.number);
CREATE INDEX ON gist_amounts USING gist (amount sys.gist_number_ops);
SELECT amount FROM gist_amounts WHERE amount >= 100;
```

The control file marks the extension as trusted and fixes the operator classes in `sys`. Creating the index requires ownership of the table.
