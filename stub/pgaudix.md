## Usage

Sources:

- [README.md](https://github.com/sipesistemas/pgaudix/blob/cd6e44480822c0963a730b6357c13525dc476bf5/README.md)
- [pgaudix.control](https://github.com/sipesistemas/pgaudix/blob/cd6e44480822c0963a730b6357c13525dc476bf5/pgaudix.control)
- [pgaudix--1.1.0--1.2.0.sql](https://github.com/sipesistemas/pgaudix/blob/cd6e44480822c0963a730b6357c13525dc476bf5/pgaudix--1.1.0--1.2.0.sql)
- [README.md](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/README.md)
- [pgaudix.control](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/pgaudix.control)
- [pgaudix--1.1.0.sql](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/pgaudix--1.1.0.sql)
- [pgaudix--1.0.0--1.1.0.sql](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/pgaudix--1.0.0--1.1.0.sql)

`pgaudix` 1.1.0 mirrors ordinary table rows into audit tables and follows supported DDL changes. This release explicitly refuses partitioned tables, partitions and inherited tables.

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

The upstream requirement is PostgreSQL 16+. Installation needs a superuser; no preload is required. Functions are not executable by `PUBLIC`. Grant schema usage and specific execution rights to table owners that need `pgaudix.enable`, `pgaudix.disable` and `pgaudix.status`; grant audit-table read access separately.

`pgaudix.app_user` and `pgaudix.app_user_ip` can record application-provided identity within a transaction. They are untrusted application declarations, distinct from the authenticated database role and client address.

### Retention and Upgrade

`pgaudix.disable(table)` stops auditing while retaining history; passing `drop_data := true` removes the audit table. Dropping a source column or table can remove its corresponding history, so disable auditing first if it must be preserved. Updates record the new row; truncation records an operation without individual deleted rows. There is no automatic retention policy.

The release includes a 1.0.0-to-1.1.0 SQL upgrade, but no verified direct path from 0.2.0. Do not assume `ALTER EXTENSION` performs a lossless migration: preserve existing audit data and plan the transition explicitly. PostgreSQL extension dependencies and mirrored table layout must be restored with the extension library available. No explicit upstream license was found.

### Optional Audit Schema in 1.1.0

`pgaudix.enable(target, audit_schema)` can place a new audit table in a separate, already-created schema; the caller needs CREATE there. Omitting the option keeps the audit table beside its source. Existing registrations retain the original source-following behavior; an explicitly chosen schema remains pinned when the source moves. Grant read access and protect audit storage independently of source-table permissions.

### Changes in 1.2.0

Release builds target PostgreSQL 18 and 19. Existing registrations keep recording all updates after the 1.1.0 upgrade. Use `pgaudix.set_ignore_columns` to skip updates that only change selected columns. Grant the new overloads explicitly if required. A dump from 1.2.0 needs at least that release on restore.
