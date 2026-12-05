## Usage

Sources:

- [pg_map.control (3.7.4)](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.4/pg_map/pg_map.control)
- [pg_lake 3.7.4](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.4)
- [3.7.0 pg_map.control](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.0/pg_map/pg_map.control)
- [3.7.0 v3.7.0](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.7.0)

- [Official pg_map README](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_map/README.md)
- [Version 3.6 control file](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_map/pg_map.control)
- [Base SQL definition](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_map/pg_map--1.2.sql)
- [Official extension tests and examples](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_map/tests/pytests/extension_test.py)

- [Upstream 3.6.0](https://github.com/Snowflake-Labs/pg_lake/releases/tag/v3.6.0)
- [3.5 to 3.6 SQL](https://github.com/Snowflake-Labs/pg_lake/blob/v3.6.0/pg_map/pg_map--3.5--3.6.sql)

`pg_map` generates strongly typed key/value map domains from PostgreSQL types. A generated map is an array of composite key/value pairs, with type-specific extraction, cardinality, entry, and operator functions. It is used by pg_lake for nested data but can also be used directly.


Release `3.7.4` supports PostgreSQL 16–19. This component uses SQL version `3.7`.

### Create and Use a Map Type

```sql
CREATE EXTENSION pg_map;

-- Requires a privileged role; PUBLIC execution is revoked.
SELECT map_type.create('text', 'integer');
-- map_type.key_text_val_int
```

Construct a value and read it through generated functions or the `->` operator:

```sql
SELECT map_type.extract(
    '{"(me,1)","(myself,2)","(i,3)"}'::map_type.key_text_val_int,
    'i'
);
-- 3

SELECT
    '{"(me,1)","(myself,2)","(i,3)"}'::map_type.key_text_val_int
    -> 'myself';
-- 2

SELECT key, value
FROM map_type.entries(
    '{"(me,1)","(myself,2)","(i,3)"}'::map_type.key_text_val_int
);
```

### Generated API

- `map_type.create(keytype regtype, valtype regtype, typname text default null)`: idempotently creates or returns a map type for a key/value pair.
- `map_type.extract(map, key)` and generated `map -> key`: return the value for a key.
- `map_type.cardinality(map)`: returns the number of entries.
- `map_type.entries(map)`: expands a map to `key, value` rows.
- Generated names normally follow `map_type.key_<keytype>_val_<valuetype>`; supply `typname` when a controlled name is required.

### Type and Lifecycle Caveats

- Array types cannot be used as map keys. Array values and nested generated map types are supported.
- A call to `map_type.create` creates PostgreSQL types, functions, and operators. Treat it as schema DDL and run it in migrations rather than per-request code.
- Generated objects are registered as dependencies of `pg_map`; dropping the extension can remove them and columns that depend on them when `CASCADE` is used.
- Map values use PostgreSQL composite-array syntax. Duplicate-key and ordering semantics should be tested for the application's chosen construction path rather than assumed from JSON objects.
- The `3.4` to `3.5` map SQL migration is empty; the generated map API remains unchanged.

### Upstream 3.6.0

Upstream 3.6.0 adds PostgreSQL 19 support and uses DuckDB 1.5.6. Deploy matching libraries and `pgduck_server`, keep `pg_extension_base` preloaded, restart loaded processes and apply the supplied SQL updates to version 3.6. This component's 3.5-to-3.6 SQL migration is empty; the matching runtime and its dependencies still need the coordinated release upgrade.

### Upgrading to 3.7.4

3.7.0 introduced SQL version 3.7. When upgrading from 3.7.3, replace the family libraries and `pgduck_server` together and restart processes holding the old code. Databases already on SQL 3.7 keep that revision. For older installations, apply the supplied SQL scripts in dependency order and check each component’s `extversion`.
