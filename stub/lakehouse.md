## Usage

Sources:

- [README.md](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/specs/lakehouse/README.md)
- [lakehouse.control](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/src/backend/access/lakehouse/lakehouse.control)
- [lakehouse--1.1.sql](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/src/backend/access/lakehouse/lakehouse--1.1.sql)
- [version.sql](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/src/test/regress/lakehouse/sql/version.sql)
- [configure.ac](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/configure.ac)
- [COPYRIGHT](https://github.com/anvai-labs/pgdatalake/blob/5c03e201cc3ec769ae075eb47bb0d27ea5a720ac/COPYRIGHT)

Exposes lakehouse storage objects in the pgdatalake kernel.

### Enable and Use

```sql
CREATE EXTENSION lakehouse;
SELECT extversion FROM pg_extension WHERE extname = 'lakehouse';
```

The tested install path is within the pgdatalake source fork based on PostgreSQL 20devel. Enable it on that matching kernel. The 1.1 SQL registers the lakehouse schema and storage options; deployment requires the kernel's own storage and catalog support. Check the implemented SQL and regression cases before relying on features described in the design.
