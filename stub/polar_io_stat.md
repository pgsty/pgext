## Usage

Sources:

- [polar_io_stat.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_io_stat/polar_io_stat.control)
- [polar_io_stat.c](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_io_stat/polar_io_stat.c)

`polar_io_stat` is included in `polardb-17`. It collects I/O timing statistics through PolarDB filesystem hooks.

### Usage on PolarDB 17

Add `polar_io_stat` to `shared_preload_libraries` alongside the configured modules and restart the server. The setting below confirms that the I/O timing hook is available.

```sql
SHOW polar_io_stat.enable_track_io_timing;
```
