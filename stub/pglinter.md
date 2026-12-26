## Usage

Sources:

- [docs/how-to/README.md](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/docs/how-to/README.md)
- [docs/examples/README.md](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/docs/examples/README.md)
- [docs/rules/README.md](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/docs/rules/README.md)
- [pglinter.control](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/pglinter.control)
- [Cargo.toml](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/Cargo.toml)
- [src/execute_rules.rs](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/src/execute_rules.rs)

`pglinter` reports database objects that violate enabled rules. Release 2.0.1 adds PostgreSQL 19 support and builds for PostgreSQL 15–19 with `pgrx` 0.20.1. After installing the server files, a role with `CREATE` on the database can enable the trusted extension.

```sql
CREATE EXTENSION pglinter;
SELECT rule_code, message,
       (pg_identify_object(classid::oid, objid::oid, objsubid)).identity AS object_name
FROM pglinter.get_violations()
WHERE rule_code = 'B001';
```

`B001` lists tables without primary keys. The function `pglinter.get_violations()` replaced `check()` and `check_rule()` in 2.0.0. Remove the filter to see all findings. Review privileges because the check runs as `SECURITY DEFINER`.

### Review and manage rules

```sql
SELECT pglinter.show_rules();
SELECT pglinter.explain_rule('B001');
SELECT pglinter.is_rule_enabled('B001');
SELECT pglinter.show_rule_queries('B001');
SELECT pglinter.list_rules();
```

Restrict rule changes to administrators. Use `pglinter.enable_rule('B001')` or `pglinter.disable_rule('B001')` to toggle this check. Save definitions with `pglinter.export_rules_to_yaml()` before importing reviewed changes with `pglinter.import_rules_from_yaml(yaml)`.

### Bulk operations and exports

`pglinter.enable_all_rules()` and `pglinter.disable_all_rules()` change every rule at once. Administrators can use `pglinter.export_rules_to_file()` and `pglinter.import_rules_from_file()` for server-side files. Manage message templates separately with `pglinter.export_rulemessages_to_yaml()` and `pglinter.import_rule_messages_from_yaml()`.

### Rule Families

**Base (B-series):** B001 tables without PK, B002 redundant indexes, B003 missing FK indexes, B004 unused indexes, B005 uppercase names, B006 unused tables, B007 cross-schema FKs, B008 FK type mismatches, B009 shared trigger functions, B010 reserved keywords, B011 multiple owners per schema, B012 composite primary keys with more than four columns, B013 row-by-row trigger processing without a `WHERE` clause.

**Cluster (C-series):** C002 insecure pg_hba.conf entries, C003 MD5 password encryption.

**Schema (S-series):** S001 no default role grants, S002 env prefixes/suffixes, S003 unsecured public schema, S004 system role ownership, S005 multiple owners per schema.
