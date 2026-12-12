## Usage

Sources:

- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/my_first_extension.control)
- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/my_first_extension--0.0.3.sql)
- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/my_first_extension.c)
- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/sql/my_first_extension-main-test.sql)

`my_first_extension` 0.0.3 is an instructional PostgreSQL extension combining a table, PL/pgSQL and C functions. The reviewed source contains a complete installation script and a regression example using `CREATE EXTENSION`. It is a learning example, not a general-purpose production feature. Upstream does not state a supported PostgreSQL-major range or publish a license grant in this revision.

### Demonstrate the Extension

Install matching native and SQL files, then enable it as a superuser in a disposable learning database. No preload setting is declared; it is nonrelocatable by the control-file default.

```sql
CREATE EXTENSION my_first_extension;
SELECT * FROM my_first_extension_table;
SELECT my_one();
SELECT my_two();
```

Installation creates `my_first_extension_table` with a serial primary key and a non-null string, seeded with one greeting row. `my_one()` is a PL/pgSQL function returning 1; `my_two()` calls a C function returning 2.

### Scope and Removal

The SQL also declares `warn_me(integer)` and a recursive `my_factorial(integer)` C example. These are teaching interfaces with limited input/error handling, not validated numerical APIs. Do not expose them as trusted application functionality without reviewing the source.

Dropping the extension removes its table and functions, including any rows added to that table. The source supplies 0.0.1-to-0.0.2 and 0.0.2-to-0.0.3 upgrade scripts; retain the matching native library when studying those transitions. No background worker, scheduler or extension dependency is declared.
