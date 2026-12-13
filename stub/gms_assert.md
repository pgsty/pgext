## Usage

Sources:

- [gms_assert.control](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_assert/gms_assert.control)
- [gms_assert--1.0.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_assert/gms_assert--1.0.sql)
- [gms_assert.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/server/gms_assert.html)
- [License](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/License)

`gms_assert` 1.0 supplies input quoting and SQL-name validation for openGauss. It is a kernel-specific compatibility extension supplied with openGauss, not a portable extension for upstream PostgreSQL.

### Use

An administrator enables the installed extension:

```sql
CREATE EXTENSION gms_assert;
SELECT gms_assert.enquote_literal('hello');
SELECT gms_assert.enquote_name('mixed_case', false);
SELECT gms_assert.simple_sql_name('table_name');
SELECT gms_assert.schema_name('public');
```

`gms_assert.noop` returns its input without validation. `gms_assert.enquote_literal` quotes a literal and checks embedded quotation pairs; `gms_assert.enquote_name` quotes an identifier and optionally uppercases it. `gms_assert.simple_sql_name` and `gms_assert.qualified_sql_name` check the documented name grammar. `gms_assert.schema_name` and `gms_assert.sql_object_name` check existing objects, subject to the caller's access.

### Boundaries

The functions validate specific properties, not complete SQL statements or authorization policy. Invalid input raises an error; do not treat the no-operation function as a validator. Preserve parameter binding for ordinary values. The extension creates the fixed `gms_assert` schema and grants schema usage to PUBLIC; review function access for application roles. Removal with CASCADE also removes dependent objects.
