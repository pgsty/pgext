## Usage

Sources:

- [CHANGELOG.md](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/CHANGELOG.md)
- [jsonb_delta.control](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/jsonb_delta.control)
- [sql/jsonb_delta--0.4.1--0.5.0.sql](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/sql/jsonb_delta--0.4.1--0.5.0.sql)
- [sql/jsonb_delta--0.5.0.sql](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/sql/jsonb_delta--0.5.0.sql)
- [CHANGELOG.md](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/CHANGELOG.md)
- [jsonb_delta.control](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/jsonb_delta.control)
- [jsonb_delta--0.4.1.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/sql/jsonb_delta--0.4.1.sql)
- [jsonb_delta--0.4.0--0.4.1.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/sql/jsonb_delta--0.4.0--0.4.1.sql)
- [CHANGELOG.md](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/CHANGELOG.md)
- [jsonb_delta.control](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/jsonb_delta.control)
- [jsonb_delta--0.4.0.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/sql/jsonb_delta--0.4.0.sql)
- [jsonb_delta--0.3.2--0.4.0.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/sql/jsonb_delta--0.3.2--0.4.0.sql)
- [Official README](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/README.md)
- [Control file](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/jsonb_delta.control)
- [Versioned SQL](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/sql/jsonb_delta--0.3.2.sql)
- [Changelog](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/CHANGELOG.md)

`jsonb_delta` 0.5.0 provides JSONB changesets, keyed array edits and merge helpers. Functions return new JSONB values; persisting a result still uses an ordinary PostgreSQL row update and MVCC.

### Core Workflow

Enable the installed extension and update an array element by its key:

```sql
CREATE EXTENSION jsonb_delta;

SELECT jsonb_array_update_where(
  '{"orders":[{"id":1,"status":"new"}]}'::jsonb,
  'orders', 'id', '1'::jsonb,
  '{"status":"shipped"}'::jsonb
);
```

The result contains the updated order. Use the returned value in an UPDATE expression when the change should persist; a standalone SELECT does not modify a stored document.

### Main Functions

- `jsonb_apply_changeset(doc, ops)` applies an ordered JSONB array of edits. Supported operations include set, remove, merge, increment and array edits; paths accept strings or arrays of segments.
- `jsonb_array_update_where` and `jsonb_array_delete_where` match an element by key and JSONB value. `jsonb_array_contains_id` tests membership; `jsonb_array_insert_where` supports sorted insertion.
- `jsonb_array_update_where_batch` groups edits for one document; `jsonb_array_update_multi_row` accepts an array of documents and returns a set of results.
- `jsonb_smart_patch_scalar`, `jsonb_smart_patch_nested` and `jsonb_smart_patch_array` merge at different scopes. `jsonb_merge_shallow` and `jsonb_merge_at_path` provide explicit merge helpers.
- `jsonb_extract_id` preserves numeric precision when extracting an identifier.

### Compatibility and Boundaries

Version 0.3.x requires PostgreSQL 14–18: the changelog explicitly drops PostgreSQL 13 despite a stale README badge and Cargo feature. No shared preload or restart is required for ordinary use. The control file sets superuser to false but does not mark the extension trusted; its SQL creates C-language functions, so installation still needs the corresponding privileges.

The extension is not relocatable. Most transformation functions are immutable, strict and parallel safe; check the versioned SQL for each signature, especially optional arguments. Changesets are limited to 10,000 operations and paths to 1,000 segments; integer increment overflow raises an error.

Version 0.3.0 corrected numeric-value matching, text/UUID batch keys and identifier precision. Version 0.3.2 adds a PostgreSQL 18 release build. Its SQL upgrade advances the version label and preserves the 0.3.1 function signatures and behavior. Earlier installations have an upgrade chain through 0.2.0 and 0.3.0. Install matching binaries before applying the SQL upgrade, and replace sessions that have loaded an older library.

### 0.5.0 Compatibility

The current release uses pgrx 0.20.1 and supports PostgreSQL 15–19. PostgreSQL 14 deployments stay on 0.3.2. The 16 SQL function signatures remain compatible. After installing matching files on a supported major, apply `ALTER EXTENSION jsonb_delta UPDATE TO '0.5.0'`.

The release restores object-type validation for array edits and applies the documented depth cap to `jsonb_array_update_where`.

Version 0.5.0 preserves untouched numbers in `jsonb_apply_changeset`. Recompute any previously rounded documents from their source data. `jsonb_merge_at_path` and `jsonb_smart_patch_nested` reject paths longer than 200 elements.
