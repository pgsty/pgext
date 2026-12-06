## Usage

Sources:


- [README.md](https://github.com/spa5k/pg_strict/blob/v1.1.0/README.md)
- [pg_strict.control](https://github.com/spa5k/pg_strict/blob/v1.1.0/pg_strict.control)
- [Cargo.toml](https://github.com/spa5k/pg_strict/blob/v1.1.0/Cargo.toml)
- [src/api.rs](https://github.com/spa5k/pg_strict/blob/v1.1.0/src/api.rs)
- [src/lib.rs](https://github.com/spa5k/pg_strict/blob/v1.1.0/src/lib.rs)
- [src/guc.rs](https://github.com/spa5k/pg_strict/blob/v1.1.0/src/guc.rs)

`pg_strict` 1.1.0 warns or blocks top-level UPDATE and DELETE statements without a WHERE clause. Current builds support PostgreSQL 15–19; PostgreSQL 13/14 users need the older 1.0.5 release.

### Enable the Hook

Append the library to the existing preload list, restart PostgreSQL and create the extension with the required administrator privileges:

```ini
shared_preload_libraries = 'pg_strict'
```

```sql
CREATE EXTENSION pg_strict;
SET pg_strict.require_where_on_update = 'on';
SET pg_strict.require_where_on_delete = 'warn';
```

Both settings accept `off`, `warn` and `on`; they default to `off`. `SET LOCAL` scopes a setting to the current transaction. Preserve existing preload libraries when enabling the hook.

### Inspect and Validate

```sql
SELECT pg_strict_version();
SELECT * FROM pg_strict_config();
SELECT pg_strict_check_where_clause('DELETE FROM t', 'DELETE');
SELECT pg_strict_validate_update('UPDATE t SET x = 1 WHERE id = 42');
SELECT pg_strict_validate_delete('DELETE FROM t WHERE id = 42');
SELECT pg_strict_enable_update();
SELECT pg_strict_warn_delete();
SELECT pg_strict_disable_delete();
```

`pg_strict_set_update_mode(mode)` and `pg_strict_set_delete_mode(mode)` set the corresponding mode. The helpers inspect statement shape; they do not execute a safe simulation of the update or prove its affected-row count.

### Limits and Upgrade

Enforcement is presence-based: any non-null WHERE clause satisfies it, including conditions that match every row. It is not an authorization boundary or a general safeguard for every nested statement shape. Version 1.1.0 updates hook compatibility for PostgreSQL 19; install the matching major's library, restart preloaded processes and use the supplied SQL files. Test representative application statements before relying on it.
