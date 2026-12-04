## Usage

Sources:

- [Upgrade SQL](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/sql/pgx_ulid--0.3.0--0.3.1.sql)

- [README.md](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/README.md)
- [pgx_ulid.control](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/pgx_ulid.control)
- [Cargo.toml](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/Cargo.toml)
- [LICENSE](https://github.com/pksunkara/pgx_ulid/blob/v0.3.1/LICENSE)

`pgx_ulid` 0.3.1 provides a binary `ulid` type, generators and casts to and from `timestamp` and `uuid`. The tag uses pgrx 0.20.1 and offers PostgreSQL 15–19 build features. The control file establishes the canonical extension name even though one README example uses the shorter name ulid.

### Generate and Query IDs

```sql
CREATE EXTENSION pgx_ulid;
SELECT gen_ulid();
CREATE TABLE users (
  id ulid NOT NULL DEFAULT gen_ulid() PRIMARY KEY,
  name text NOT NULL
);
ALTER TABLE users
ADD COLUMN created_at timestamp GENERATED ALWAYS AS (id::timestamp) STORED;
SELECT * FROM users
WHERE id BETWEEN '2023-09-15'::timestamp::ulid
            AND '2023-09-16'::timestamp::ulid;
```

Installation requires a superuser. Ordinary generation and casts do not need preload. Casting a timestamp to ULID creates a zero-filled value with the timestamp prefix; choose interval boundaries appropriate to the application's query.

### Monotonic Generation

Only the monotonic generator requires shared memory. Preserve other preload entries, add the library and restart:

```ini
shared_preload_libraries = 'pgx_ulid'
```

```sql
SELECT gen_monotonic_ulid();
```

`gen_monotonic_ulid()` uses shared memory and an LWLock to retain the last generated value. It can raise an error on overflow. This is an instance-local generator, not a cross-cluster ordering guarantee. Installing another binary version is separate from migrating an existing database; inspect the available extension update paths before changing SQL objects.

### Version 0.3.1

The release adds an implicit cast from exactly 16 bytes to `ulid`; invalid lengths raise an error. Generators and min/max aggregates are now declared parallel safe, and the B-tree operator family enables index deduplication. After installing matching files and replacing sessions that loaded the old library, apply the supplied SQL update; preloaded instances require a restart.

```sql
ALTER EXTENSION pgx_ulid UPDATE TO '0.3.1';
SELECT decode('0186cb6525d781da815c7e25a6bfe7db', 'hex')::ulid;
```

The tag includes both 0.2.3-to-0.3.0 and 0.3.0-to-0.3.1 update scripts. Verify that the installed package includes the required path before updating an older database.
