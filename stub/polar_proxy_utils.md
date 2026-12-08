## Usage

Sources:

- [polar_proxy_utils.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_proxy_utils/polar_proxy_utils.control)
- [polar_proxy_utils--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_proxy_utils/polar_proxy_utils--1.0.sql)

`polar_proxy_utils` is included in `polardb-17`. It stores and lists routing strategies for the PolarDB proxy.

### Usage on PolarDB 17

The SQL view reports the name, routing type, read/write mode and last modification. The underlying table is managed through `polar_add_proxy_routing_strategy` and `polar_delete_proxy_routing_strategy`.

```sql
CREATE EXTENSION IF NOT EXISTS polar_proxy_utils;
SELECT * FROM polar_proxy_all_routing_strategy;
```
