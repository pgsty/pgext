## Usage

Sources:

- [polar_smgrperf.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_smgrperf/polar_smgrperf.control)
- [polar_smgrperf--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_smgrperf/polar_smgrperf--1.0.sql)

`polar_smgrperf` is included in `polardb-17`. It benchmarks PolarDB storage-manager block operations.

### Usage on PolarDB 17

The query returns the benchmark file location. On a test instance, `polar_smgrperf_prepare` allocates the test file, `polar_smgrperf_read` measures block access and `polar_smgrperf_cleanup` removes the file.

```sql
CREATE EXTENSION IF NOT EXISTS polar_smgrperf;
SELECT polar_smgrperf_filepath();
```
