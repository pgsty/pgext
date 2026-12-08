## Usage

Sources:

- [polar_resource_manager.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_resource_manager/polar_resource_manager.control)
- [polar_resource_manager.c](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_resource_manager/polar_resource_manager.c)

`polar_resource_manager` is included in `polardb-17`. It runs a PolarDB background worker to reclaim session memory under pressure.

### Usage on PolarDB 17

Add `polar_resource_manager` to `shared_preload_libraries` and restart. The worker can terminate sessions when memory thresholds are reached. Review `polar_resource_manager.enable_terminate_active` before enabling it on a busy cluster.

```sql
SHOW polar_resource_manager.enable_resource_manager;
```
