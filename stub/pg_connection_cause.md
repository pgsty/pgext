## Usage

Sources:

- [README.md](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/CHANGELOG.md)
- [pg_connection_cause.control](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/pg_connection_cause.control)
- [pg_connection_cause--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/pg_connection_cause--0.1.0--0.2.0.sql)
- [pg_connection_cause--0.2.0.sql](https://api.pgxn.org/src/pg_connection_cause/pg_connection_cause-0.2.0/pg_connection_cause--0.2.0.sql)
- [README.md](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/README.md)
- [pg_connection_cause.control](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/pg_connection_cause.control)
- [INSTALL.md](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/CHANGELOG.md)
- [pg_connection_cause--0.1.0.sql](https://github.com/apjapj/pg_connection_cause/blob/886f20b3738124aaee76cdc17e9383ea7946c6bf/pg_connection_cause--0.1.0.sql)

`pg_connection_cause` groups client sessions by role, application and state to explain connection pressure. Install the SQL files for PostgreSQL 14 or later. A superuser can enable it without preloading a library or restarting the server.

```sql
CREATE EXTENSION pg_connection_cause;
SELECT role_name, application_name, state, connections, release_timeout
FROM connection_cause()
WHERE rank IS NOT NULL
ORDER BY rank;
```

Grant readers `EXECUTE` on the reporting functions. Attributing sessions owned by other roles requires `pg_read_all_stats`. Inspect the unfiltered report for `unattributed_rows` before drawing conclusions. `connection_cause_command` suggests an action for one session. Verify the session and its transaction first, since disconnecting a client can roll back its work.

### Changes in 0.2.0

On the primary, schedule `connection_cause_sample()` to record slot use by role, database, application and state. Use `connection_cause_at(moment, max_gap)` to find the latest sample at or before an incident. The default tolerance is 15 minutes. Schedule `connection_cause_prune()` separately to retain seven days by default. Samples omit query text and client addresses.
