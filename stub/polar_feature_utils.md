## Usage

Sources:

- [polar_feature_utils.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_feature_utils/polar_feature_utils.control)
- [polar_feature_utils--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_feature_utils/polar_feature_utils--1.0.sql)

`polar_feature_utils` is included in `polardb-17`. It reports feature usage counters from the PolarDB kernel.

### Usage on PolarDB 17

The view pairs feature names with counters from the kernel. PolarDB initializes this extension in new clusters.

```sql
CREATE EXTENSION IF NOT EXISTS polar_feature_utils;
SELECT * FROM polar_feature_utils.polar_unique_feature_usage;
```
