## Usage

Sources:

- [CHANGELOG.md](https://api.pgxn.org/src/pg_snowid/pg_snowid-3.5.0/CHANGELOG.md)
- [pg_snowid--3.4.5--3.5.0.sql](https://api.pgxn.org/src/pg_snowid/pg_snowid-3.5.0/sql/pg_snowid--3.4.5--3.5.0.sql)
- [README.md](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/README.md)
- [pg_snowid.control](https://api.pgxn.org/src/pg_snowid/pg_snowid-3.5.0/pg_snowid.control)
- [lib.rs](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/src/lib.rs)
- [generators.rs](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/src/generators.rs)
- [CHANGELOG.md](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/CHANGELOG.md)
- [pg_snowid--3.4.4--3.4.5.sql](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/sql/pg_snowid--3.4.4--3.4.5.sql)
- [Cargo.toml](https://github.com/rixlhq/snowid-postgres/blob/1c6dc7205c698a4b59d0117b5b32246260e53883/Cargo.toml)

pg_snowid generates time-ordered 64-bit Snowflake-like identifiers and compact Base62 representations in PostgreSQL. It keeps per-key generators in shared memory and needs a distinct node ID for each PostgreSQL instance in a distributed deployment.

### Core Workflow

Add `pg_snowid` to `shared_preload_libraries`, restart PostgreSQL, create the extension, and set the node before generating any ID:

```sql
CREATE EXTENSION pg_snowid;

SELECT snowid_set_node(5::smallint);

CREATE TABLE event (
  id bigint PRIMARY KEY DEFAULT snowid_generate(1::oid),
  payload jsonb NOT NULL
);

INSERT INTO event(payload) VALUES ('{"kind":"created"}');
SELECT id, snowid_get_timestamp(id) FROM event;
```

The generator key passed to `snowid_generate` is an integer-like OID value. Keep a stable, documented key per ID domain; it selects shared generator state but is not encoded in the resulting ID.

### Important Objects

- `snowid_set_node` sets node ID 0 through 1023 before any generator is created; the default is 1.
- `snowid_get_node` returns the active node ID.
- `snowid_generate` and `snowid_generate_base62` generate one numeric or Base62 ID.
- `snowid_try_generate` and `snowid_try_generate_base62` return null instead of moving logical time ahead.
- `snowid_generate_batch` and `snowid_try_generate_batch` reserve up to 100,000 IDs.
- `snowid_get_timestamp` and `snowid_get_timestamp_base62` extract the millisecond timestamp.
- `snowid_stats` reports node and generator state.

### Operational Notes

Under sustained load, normal generation advances a logical timestamp rather than waiting, so an embedded timestamp can be ahead of wall-clock time. The try variants preserve wall-clock behavior but may return null or a short batch. Node ID is not derived automatically; reusing it across instances risks collisions, and changing it after a generator exists requires a PostgreSQL restart. Separate generator keys are independent and the key is absent from the bit layout, so do not assume global uniqueness across keys without an application-level test and constraint strategy.

### Generator limits in 3.4.5

PostgreSQL 18 and 19 share the same limits. The lock-free table holds 1,024 distinct keys across the server until restart. Use stable keys between 1 and 2,147,483,647. Allocating one per request can exhaust the table. The timestamp is a millisecond offset from 2024-01-01 UTC. Convert it before comparing it with wall-clock time.

```sql
SELECT to_timestamp((snowid_get_timestamp(id) + 1704067200000) / 1000.0)
FROM event;
```

Replace the preloaded library for the correct server major, restart, then check the installed SQL upgrade path. Reapply the node ID before the first write after every restart or failover.

### CloudNativePG in 3.5.0

The release adds a CloudNativePG extension image build and records the image digest. When using that delivery method, check the digest and PostgreSQL major version before rollout. An image alone does not configure `shared_preload_libraries` or assign a unique node ID.
