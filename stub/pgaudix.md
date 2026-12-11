## Usage

Sources:

- [1.2.2 usage and upgrade guide](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/README.md)
- [Extension control](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix.control)
- [1.2.2 SQL](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix--1.2.2.sql)
- [1.2.0 to 1.2.1](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix--1.2.0--1.2.1.sql)
- [1.2.1 to 1.2.2](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix--1.2.1--1.2.2.sql)

`pgaudix` 1.2.2 mirrors ordinary table rows into audit tables and follows supported DDL changes. This release explicitly refuses partitioned tables, partitions and inherited tables.

### Core Workflow

```sql
CREATE EXTENSION pgaudix;
CREATE TABLE audit_example (id bigint PRIMARY KEY, amount numeric);
SELECT pgaudix.enable('audit_example'::regclass);
INSERT INTO audit_example VALUES (1, 10);
UPDATE audit_example SET amount = 20 WHERE id = 1;
SELECT audit_operation, id, amount FROM audit_example_audit ORDER BY audit_id;
SELECT * FROM pgaudix.status();
```

### Privileges and Identity

The 1.2.2 README requires PostgreSQL 18 or later. Installation needs a superuser; no preload is required. Functions are not executable by `PUBLIC`. Grant schema usage and specific execution rights to table owners that need `pgaudix.enable`, `pgaudix.disable` and `pgaudix.status`; grant audit-table read access separately.

`pgaudix.app_user` and `pgaudix.app_user_ip` can record application-provided identity within a transaction. They are untrusted application declarations, distinct from the authenticated database role and client address.

### Retention and Upgrade

`pgaudix.disable(table)` stops auditing while retaining history; passing `drop_data := true` removes the audit table. Dropping a source column or table can remove its corresponding history, so disable auditing first if it must be preserved. Updates record the new row; truncation records an operation without individual deleted rows. There is no automatic retention policy.

For a restore, install the extension library first and restore the audit registry and mirrored tables together.

### Optional Audit Schema in 1.1.0

`pgaudix.enable(target, audit_schema)` can place a new audit table in a separate, already-created schema; the caller needs CREATE there. Omitting the option keeps the audit table beside its source. Existing registrations retain the original source-following behavior; an explicitly chosen schema remains pinned when the source moves. Grant read access and protect audit storage independently of source-table permissions.

### Changes in 1.2.0

Release builds target PostgreSQL 18 and 19. Existing registrations keep recording all updates after the 1.1.0 upgrade. Use `pgaudix.set_ignore_columns` to skip updates that only change selected columns. Grant the new overloads explicitly if required. A dump from 1.2.0 needs at least that release on restore.

### Upgrade from 1.2.0 to 1.2.2

Back up audit history before applying the update. The 1.2.1 step removes stale audit columns whose source columns were previously dropped through cascading DDL. This also removes the history in those columns. Version 1.2.2 corrects the instructions issued when an audit table needs rebuilding: the suggested `pgaudix.enable` call now preserves the configured audit schema and ignored columns. Preserve the old audit table when its history is needed. The patch keeps the same API and registry layout.

```sql
ALTER EXTENSION pgaudix UPDATE TO '1.2.2';
```
