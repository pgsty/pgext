## Usage

Sources:

- [README.md](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/README.md)
- [ChangeLog](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/ChangeLog)
- [extension/pg_ebr.control](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/extension/pg_ebr.control)
- [extension/Makefile](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/extension/Makefile)
- [extension/src/30_editions.sql](https://github.com/HexaCluster/PG_EBR/blob/839c0dce21c0309247ae2b6f2541d539f21d3dcd/extension/src/30_editions.sql)

`pg_ebr` lets sessions select different editions of database objects while an application is being upgraded. Upstream supports PostgreSQL 18 and 19. Install the matching library and SQL, add `pg_ebr` to `shared_preload_libraries` and restart. Alternatively, load it for all participating sessions through `session_preload_libraries`. A superuser installs the event triggers with the extension.

```sql
CREATE EXTENSION pg_ebr;
SELECT ebr.current_edition();
CALL ebr.create_edition('v2');
CALL ebr.set_edition('v2');
SELECT ebr.current_edition();
```

Run this example in a test database. The initial edition is `ora$base`. Editions form a single chain. Verify how the hooks resolve names and how editioning views and cross-edition triggers handle concurrent writes before migrating an application.
