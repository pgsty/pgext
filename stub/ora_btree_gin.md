## Usage

Sources:

- [IvorySQL 6.0](https://github.com/IvorySQL/IvorySQL/releases/tag/IvorySQL_6.0)
- [IvorySQL 5.7 · aa3bf9e36825](https://github.com/IvorySQL/IvorySQL/commit/aa3bf9e36825659d45260a28dfc614da0008c090)
- [ora_btree_gin.control](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gin/ora_btree_gin.control)
- [ora_btree_gin--1.0.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gin/ora_btree_gin--1.0.sql)
- [number.sql](https://github.com/IvorySQL/IvorySQL/blob/IvorySQL_6.0/contrib/ora_btree_gin/sql/number.sql)

The extension adds GIN operator classes for IvorySQL types, including `sys.number`. It supports indexed comparisons on these scalar values and can share a multicolumn GIN index with other GIN operator classes.

IvorySQL 6.0 is based on PostgreSQL 19.0 and ships `ora_btree_gin` at SQL version `1.0`. The PostgreSQL 18.7 package uses a snapshot of the IvorySQL 5.7 stable branch.

Install `ivorysql_ora` in the database first. This example indexes a numeric column with `sys.gin_number_ops`.

```sql
CREATE EXTENSION IF NOT EXISTS ora_btree_gin;
CREATE TEMP TABLE gin_amounts (amount sys.number);
CREATE INDEX ON gin_amounts USING gin (amount sys.gin_number_ops);
SELECT amount FROM gin_amounts WHERE amount >= 100;
```

The control file marks the extension as trusted and fixes the operator classes in `sys`. Creating the index requires ownership of the table.
