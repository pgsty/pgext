## Usage

Sources:

- [README.md](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/README.md)
- [pgflake.control](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake.control)
- [pgflake.c](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake.c)
- [pgflake--0.0.2.sql](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake--0.0.2.sql)
- [pgflake--0.0.1--0.0.2.sql](https://github.com/mausimag/pgflake/blob/3314cd785743ffa580712c740192c5d238ba1cf6/pgflake--0.0.1--0.0.2.sql)

`pgflake` 0.0.2 generates 64-bit identifiers with 41 bits of elapsed milliseconds, 10 instance bits and 12 sequence bits. It now coordinates sessions through shared memory. Upstream tested this release on PostgreSQL 18.

Add `pgflake` to `shared_preload_libraries` and restart the server. Keep `pgflake.start_epoch` in Unix milliseconds consistent across generators. Assign each generator a distinct `pgflake.instance_id` and use identical settings across its sessions. Install as a superuser.

```sql
CREATE EXTENSION pgflake;
CREATE TABLE events (id bigint PRIMARY KEY DEFAULT pgflake_generate());
INSERT INTO events DEFAULT VALUES
RETURNING id, pgflake_extract_time(id), pgflake_extract_instance(id),
          pgflake_extract_sequence(id);
```

To upgrade from 0.0.1, install the new files, preload and restart, then run `ALTER EXTENSION pgflake UPDATE TO '0.0.2'` in each database. The generator rejects a backward clock until it catches up. Shared state resets on restart, so synchronize clocks and keep a uniqueness constraint.
