## Usage

Sources:

- [sql/pgnats--1.1.1--2.0.0.sql](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/sql/pgnats--1.1.1--2.0.0.sql)

- [Upstream README](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/README.md)
- [Installation guide](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/INSTALL.md)
- [Extension control file](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/pgnats.control)
- [Extension Cargo manifest](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/Cargo.toml)
- [Version 1.1.0 upgrade SQL](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/sql/pgnats--1.0.0--1.1.0.sql)

- [1.1.1 changelog](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/CHANGELOG.md)

`pgnats` connects SQL functions to a NATS server for publish/request messaging, JetStream, key-value storage, object storage, and optional subject subscriptions. Preloading is specifically required for `nats_subscribe` and `nats_unsubscribe` background-worker support:

```ini
shared_preload_libraries = 'pgnats.so'
```

Restart PostgreSQL, create the extension and its single allowed NATS foreign server, then call the messaging API:

```sql
CREATE EXTENSION pgnats;

CREATE SERVER nats_fdw_server
  FOREIGN DATA WRAPPER pgnats_fdw
  OPTIONS (host 'nats.example.net', port '4222', capacity '128');

SELECT nats_publish_jsonb(
  'events.order.created',
  '{"id":42}'::jsonb
);

SELECT nats_request_text('service.echo', 'ping', 1000);
```

### Compatibility and Privileges

Version2.0.0 supports PostgreSQL15–18; PostgreSQL14 needs an older release. The SQL API is unchanged. Subscription callbacks accept one bytea argument; subscription, key-value and object-store functions depend on build features. Restrict EXECUTE and NATS-side ACLs, and configure TLS as needed. Only one pgnats_fdw server is allowed per database.

### Upgrade to 2.0.0

The release uses Luxms' pgrx0.20.1 fork and updates security-sensitive dependencies. Install matching binaries for the PostgreSQL major and restart PostgreSQL to replace loaded libraries and subscription workers. An explicit1.1.1-to2.0.0 SQL upgrade is included:

```sql
ALTER EXTENSION pgnats UPDATE TO '2.0.0';
```
