## Usage

Sources:

- [README.md](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/README.md)
- [pg_lakekeeper.control](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/pg_lakekeeper.control)
- [Makefile](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/Makefile)
- [010_bind.sql](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/sql/010_bind.sql)
- [020_meta.sql](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/sql/020_meta.sql)
- [LICENSE](https://github.com/lakekeeper/pg_lakekeeper/blob/6644ffaedebfc7f9872c19b343bacd3a9664d228/LICENSE)

Read-only SQL views over the Lakekeeper Iceberg catalog.

### Enable and Use

```sql
CREATE EXTENSION pg_lakekeeper;
SELECT * FROM pglakekeeper.check_schema();
SELECT * FROM pglakekeeper.tabular LIMIT 10;
```

Install the generated extension files into Lakekeeper's PostgreSQL 15–18 database. The source targets Lakekeeper 0.14.0. `security_invoker` views use the caller's privileges on the underlying tables. Set `pg_lakekeeper.lakekeeper_schema` when restoring to an empty database, and check the binding after upgrades.
