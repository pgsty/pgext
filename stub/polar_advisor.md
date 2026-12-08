## Usage

Sources:

- [polar_advisor.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_advisor/polar_advisor.control)
- [polar_advisor--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_advisor/polar_advisor--1.0.sql)

`polar_advisor` is included in `polardb-17`. It schedules PolarDB maintenance windows and selects indexes for reindexing.

### Usage on PolarDB 17

The window settings govern maintenance actions. Version 1.1 adds `polar_advisor.get_indexes_to_reindex` to identify candidates.

```sql
CREATE EXTENSION IF NOT EXISTS polar_advisor;
SELECT * FROM polar_advisor.get_advisor_window();
```
