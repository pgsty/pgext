## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/README.md)
- [pg_index_waste.control](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/pg_index_waste.control)
- [INSTALL.md](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/CHANGELOG.md)
- [pg_index_waste--0.2.0.sql](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/pg_index_waste--0.2.0.sql)
- [pg_index_waste--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/pg_index_waste--0.1.0--0.2.0.sql)

`pg_index_waste` finds invalid, duplicate and apparently unused indexes and explains the limits of the statistics. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser. The extension itself needs no preload or restart.

```sql
CREATE EXTENSION pg_index_waste;
SELECT * FROM index_waste_text(interval '30 days');
```

The interval is the requested observation window. Check statistics resets, seasonal workloads and constraint usage before removing an index. Readers need `EXECUTE` on the report functions. For a physical measurement, `index_waste_bloat(oid)` additionally needs `pgstattuple` and permission to call `pgstatindex()`. The optional scan adds I/O. `index_waste_command()` only prints suggestions.

### Upgrade to 0.2.0

After installing the new files, upgrade from 0.1.0 with `ALTER EXTENSION pg_index_waste UPDATE TO '0.2.0'`. Schedule `index_waste_sample()` to record history. Use `index_waste_scans_still(interval)` to check how long scan counts have stayed unchanged within a single statistics window. `index_waste_prune(interval)` keeps 90 days by default.
