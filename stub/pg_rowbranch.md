## Usage

Sources:

- [README.md](https://github.com/JoongHyuk-Shin/pg_rowbranch/blob/dbf1af06eb3758a1f81b9f56e072611848c7420c/README.md)
- [pg_rowbranch.control](https://github.com/JoongHyuk-Shin/pg_rowbranch/blob/dbf1af06eb3758a1f81b9f56e072611848c7420c/pg_rowbranch.control)
- [pg_rowbranch--0.1.sql](https://github.com/JoongHyuk-Shin/pg_rowbranch/blob/dbf1af06eb3758a1f81b9f56e072611848c7420c/pg_rowbranch--0.1.sql)

`pg_rowbranch` 0.1.2 lets sessions change rows on a named branch and review the differences before merging. On PostgreSQL 18 add `pg_rowbranch` to `shared_preload_libraries` without removing existing entries, then restart. Run this example as a superuser in a fresh test database.

```sql
CREATE EXTENSION pg_rowbranch;
CREATE TABLE prices (id int PRIMARY KEY, amount int);
INSERT INTO prices VALUES (1, 20);
SELECT rowbranch.enable('prices');
SELECT rowbranch.create_branch('sale');
SET rowbranch.branch = 'sale';
UPDATE prices SET amount = 16 WHERE id = 1;
RESET rowbranch.branch;
SELECT * FROM rowbranch.diff('sale');
SELECT * FROM rowbranch.conflicts('sale');
```

The original row on `main` still holds 20. After reviewing conflicts, `rowbranch.merge('sale')` applies the changes to its parent. Reset branch selection before returning a connection to a pool.

`rowbranch.enable` requires a primary key and only `main` may exist at that point. It replaces the table interface with a view over internal storage. Review DDL and privilege restrictions before adoption. Temporary and partitioned tables are excluded.
