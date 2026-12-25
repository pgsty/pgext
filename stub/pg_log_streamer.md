## Usage

Sources:

- [README.md](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/README.md)
- [pg_log_streamer/pg_log_streamer.control](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/pg_log_streamer/pg_log_streamer.control)
- [pg_log_streamer/Cargo.toml](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/pg_log_streamer/Cargo.toml)
- [pg_log_streamer/src/lib.rs](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/pg_log_streamer/src/lib.rs)

`pg_log_streamer` 1.0.0 forwards server log events through a shared ring buffer and a QUIC background worker on PostgreSQL 14–18. Start `pg_log_receiver` with a certificate valid for its IP address. Keep existing preload entries when adding the following settings to `postgresql.conf`.

```ini
shared_preload_libraries = 'pg_log_streamer'
pg_log_streamer.server_addr = '127.0.0.1:4433'
pg_log_streamer.min_severity = 8
```

Restart the server to start the worker. The address must be an IP literal with a port. Severity 8 starts at WARNING. For a private CA, set `pg_log_streamer.tls_ca_path` to its PEM bundle. As a superuser, install the statistics function in a monitoring database.

```sql
CREATE EXTENSION pg_log_streamer;
SELECT * FROM pg_log_streamer_stats();
```

SQL registration alone does not start the worker. Messages can be lost when the buffer fills or the receiver is unavailable. Monitor drops, restrict receiver access and retain local logs.
