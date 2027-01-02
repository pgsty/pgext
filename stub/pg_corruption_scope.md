## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/CHANGELOG.md)
- [pg_corruption_scope.control](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/pg_corruption_scope.control)
- [pg_corruption_scope--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/pg_corruption_scope--0.1.0--0.2.0.sql)
- [pg_corruption_scope--0.2.0.sql](https://api.pgxn.org/src/pg_corruption_scope/pg_corruption_scope-0.2.0/pg_corruption_scope--0.2.0.sql)
- [README.md](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/README.md)
- [pg_corruption_scope.control](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/pg_corruption_scope.control)
- [INSTALL.md](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/CHANGELOG.md)
- [pg_corruption_scope--0.1.0.sql](https://github.com/apjapj/pg_corruption_scope/blob/a3b881cc5c444ff27eb6dce2843193f955498194/pg_corruption_scope--0.1.0.sql)

`pg_corruption_scope` summarizes checksum failures, recorded damage and verification coverage on PostgreSQL 14–19. Install the SQL files and run the following as a superuser in each database to inspect. It needs no preload or restart.

```sql
CREATE EXTENSION pg_corruption_scope;
SELECT * FROM corruption_scope();
```

The summary reads existing evidence. For active checks, install `amcheck` in the same database and restrict execution of its functions to designated operators. `corruption_scope_check` records results for the selected relation and related objects. Plan for I/O and locks. A `not established` result means the check could not establish a verdict. The extension does not repair data.

### Changes in 0.2.0

Run `corruption_scope_collation_risk()` to list indexes affected by a collation version change. Check the listed indexes against their tables before planning a rebuild. A missing B-tree entry and a failed page read can both yield `XX001`. The report now distinguishes them. Review collation changes and any incorrectly declared `IMMUTABLE` functions before relying on `REINDEX`.
