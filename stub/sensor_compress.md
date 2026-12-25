## Usage

Sources:

- [README.md](https://github.com/LiukerSun/pg_sensor_compress/blob/abcc7887ec85e9bac6cbe67612739df0846c2ba8/README.md)
- [sensor_compress.control](https://github.com/LiukerSun/pg_sensor_compress/blob/abcc7887ec85e9bac6cbe67612739df0846c2ba8/sensor_compress.control)
- [README.md](https://github.com/LiukerSun/pg_sensor_compress/blob/abcc7887ec85e9bac6cbe67612739df0846c2ba8/docs/2.0.0/README.md)
- [sensor_compress--2.0.0.sql](https://github.com/LiukerSun/pg_sensor_compress/blob/abcc7887ec85e9bac6cbe67612739df0846c2ba8/src/sensor_compress--2.0.0.sql)

`sensor_compress` 2.0.0 archives older rows from append-heavy PostgreSQL 18 tables. Install the server library with Zstandard support in a fresh database as a superuser. `LOAD` enables the query optimizer for this session without a restart. The following example rolls back the test data.

```sql
CREATE EXTENSION sensor_compress;
LOAD 'sensor_compress';
BEGIN;
CREATE TEMP TABLE events (recorded_at timestamptz, message text);
INSERT INTO events VALUES (now() - interval '8 days', 'old'), (now(), 'new');
CALL sensor_compress.configure_archive(
    'pg_temp.events', 'recorded_at', hot_days => 7, block_seconds => 3600
);
SELECT sensor_compress.compress_expired('pg_temp.events');
SELECT message FROM events_all ORDER BY recorded_at;
ROLLBACK;
```

The owner configures a seven-day hot window with hourly blocks. Schedule `sensor_compress.compress_expired` separately. Inserts alone do not archive rows. The base table retains the recent row while `events_all` returns both.

There is no in-place upgrade from 1.x. Keep the old instance, verify its backup and pause writes and archiving. Export from the `*_all` views with access to every project. Check counts and contents in a separate 2.0.0 database before enabling archiving again.
