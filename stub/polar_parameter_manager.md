## Usage

Sources:

- [polar_parameter_manager.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_parameter_manager/polar_parameter_manager.control)
- [polar_parameter_manager--1.1.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_parameter_manager/polar_parameter_manager--1.1.sql)

`polar_parameter_manager` is included in `polardb-17`. It exposes PolarDB parameter settings and forced-parameter metadata.

### Usage on PolarDB 17

Use `polar_parameter.parameter_infos_memory` to inspect settings in memory. The separate `polar_parameter.parameter_infos_force` table holds forced settings.

```sql
CREATE EXTENSION IF NOT EXISTS polar_parameter_manager;
SELECT * FROM polar_parameter.parameter_infos_memory LIMIT 10;
```
