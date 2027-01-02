## Usage

Sources:

- [README.md](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/README.md)
- [docs/src/content/docs/getting-started/installation.md](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/docs/src/content/docs/getting-started/installation.md)
- [plexaridb.control](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/plexaridb.control)
- [Makefile](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/Makefile)
- [sql/extension/versions/plexaridb--0.3.1.sql](https://github.com/plexari/plexaridb/blob/eaea2d6787621033dbed68ed3005a1cd0c1c1a89/sql/extension/versions/plexaridb--0.3.1.sql)

`plexaridb` adds graph storage, Cypher queries and hybrid search to PostgreSQL 15–18. Install the server library and SQL scripts. Use a database administrator with permission to create the extension and its native functions. Check the installed version in the extension schema.

```sql
CREATE EXTENSION plexaridb;
SELECT plexaridb.pdb_version();
```

For the shared graph store, saved projections and background maintenance, add `plexaridb` to `shared_preload_libraries` and restart PostgreSQL. Basic installation also works without preloading. Enable `vector` separately when using the optional vector integration. The external Bolt service has its own connection and authentication settings.
