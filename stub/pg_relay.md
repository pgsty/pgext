## Usage

Sources:

- [Release README](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/README.md)
- [Extension control](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/pg_relay.control)
- [Initial install SQL](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/sql/pg_relay--1.0.sql)
- [Version 1.5 upgrade](https://gitlab.com/pebble-it/pg_relay/-/blob/5a3c4c14b6679cdbdf9880ae5d7fc7ea87ce5a33/sql/pg_relay--1.4--1.5.sql)

`pg_relay` enqueues events in the caller’s transaction. After commit, a separate Processor polls the queue, executes the SQL registered for the channel and records its outcome. Rolling back the transaction also rolls back the event.

### Basic use

```sql
CREATE EXTENSION pg_relay;
SELECT pgrelay.register('calibration_example', 'SELECT $1::bigint');
SELECT pgrelay.notify('calibration_example', '42');
```

Upstream supports self-managed PostgreSQL 15 and later. Install as an administrator in the fixed `pgrelay` schema and register channels with an authorized role. Release 1.5.0 installs SQL extension version 1.5.

### Runtime behavior

Run the `pg_relay` executable against the same database with a role authorized to process the queue. Creating the extension alone leaves the Processor stopped. Review completed dispatches in `pgrelay.log`.
