## Usage

Sources:

- [Official release source](https://github.com/Haiwen-Yin/pg_splitjson/releases/tag/v0.5.0)

- [Current upstream](https://github.com/Haiwen-Yin/pg_splitjson/blob/v0.4.0/RELEASE_NOTE.md)
- [Current upstream](https://github.com/Haiwen-Yin/pg_splitjson/blob/v0.4.0/docs/api-reference.md)
- [Current upstream](https://github.com/Haiwen-Yin/pg_splitjson/blob/v0.4.0/docs/production-runbook.md)
- [Current upstream](https://github.com/Haiwen-Yin/pg_splitjson/blob/v0.4.0/sql/pg_splitjson--0.3.0--0.4.0.sql)

- [README.md](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/README.md)
- [docs/api-reference.md](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/docs/api-reference.md)
- [docs/support-matrix.md](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/docs/support-matrix.md)
- [docs/production-runbook.md](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/docs/production-runbook.md)
- [sql/pg_splitjson--0.3.0.sql](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/sql/pg_splitjson--0.3.0.sql)
- [sql/pg_splitjson--0.2.0--0.3.0.sql](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/sql/pg_splitjson--0.2.0--0.3.0.sql)
- [pg_splitjson.control](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/pg_splitjson.control)
- [CHANGELOG.md](https://github.com/Haiwen-Yin/pg_splitjson/blob/9982e76f8ebf6bc7e08a7efc10d240f21cc76b5a/CHANGELOG.md)

`pg_splitjson` 0.5.0 supports frequent JSON field updates. Upstream validation covers PostgreSQL 18.7 on Linux x86_64; other minors and architectures are not promised. Managed views expose a complete document while dedicated operations can update existing hot fields without rewriting the cold template.

### Core Workflow

```sql
CREATE EXTENSION pg_splitjson;
SELECT splitjson.create_table('public.events', '[["counter"],["state"]]'::jsonb);
INSERT INTO public.events(id, doc)
VALUES (1, '{"counter":1,"state":"new","payload":{"body":"cold"}}');
SELECT splitjson.set_field('public.events', 1, ARRAY['state'], '"ready"'::jsonb);
SELECT splitjson.increment_field('public.events', 1, ARRAY['counter'], 1);
SELECT * FROM public.events;
```

### Operational Boundaries

Run creation, migration and index-management functions as the extension installer. Grant application access to the business view and API schema, keeping private storage inaccessible. `splitjson.set_fields` batches updates; `splitjson.increment_field` increments under a row lock; `splitjson.get_field` and `splitjson.find_ids` read fields; `splitjson.create_path_index` adds a B-tree; `splitjson.drop_table` removes managed objects.

Declare 1–64 nonoverlapping hot paths. Missing fields, structural changes and ordinary whole-document updates can repack the document. Index maintenance, WAL, row locks and vacuum costs remain. Ordinary concurrent view updates can raise `40001` and require an application retry.

Optional SELECT rewriting requires loading the library before planning, using `LOAD 'pg_splitjson'` or session preload; control it with `splitjson.enable_query_rewrite`. The core API does not require a server-wide preload or restart. Formal releases support the 0.1.0 → 0.2.0 → 0.3.0 upgrade chain; unrecognized early prototypes still need logical migration. `splitjson.migrate_table` copies a snapshot into a new view; it does not synchronize subsequent writes or copy all constraints and permissions.

### Conditional Writes and Access Control

`splitjson.row_revision` returns an `epoch:id:revision` token; `splitjson.set_fields_if_revision` rejects stale writes with `40001`. `splitjson.apply_patch` supports RFC 6902 except root-document removal, `splitjson.merge_patch` supports RFC 7396, and `splitjson.upsert_document` writes whole documents. Fixed nonnegative array indexes can appear in hot paths. Ordinary views do not support ON CONFLICT.

`splitjson.enable_rls` and `splitjson.set_policy` apply caller-aware policies on private storage while applications use business views. Policy expressions cannot reference cold data, whole documents, subqueries or user-defined functions. `splitjson.create_partitioned_table` supports only HASH/RANGE partitioning by the identifier column.

### Upgrade, Backup and Recovery

Back up first and install matching libraries on every node, then run `ALTER EXTENSION pg_splitjson UPDATE TO '0.3.0'`. Recreate sessions that loaded the old library. Back up the whole database; exporting only the business view omits private storage.

After backup restore, PITR or takeover, call `splitjson.reinitialize_table` before writes, choosing `restore`, `recovery` or `takeover` for the actual event, then run `splitjson.check_all(true)`. This rotates the revision-token epoch. Online migration uses a separate WAL workflow; native publication/subscription supports identical layouts only. Fence the previous writer before takeover; dual-primary writes are unsupported.

### 0.4.0 writes and maintenance

`splitjson.update_rows` applies one atomic request to 0–1000 distinct IDs, with 1–64 ordered operations per row. It locks IDs in order, checks optional revision tokens under lock and writes each changed row once. A stale token or constraint failure rolls back the complete request. `splitjson.explain_update` diagnoses hot routing without taking a row write lock or reading cold data. Opt-in session counters survive rollback and are not committed audit totals.

0.4.0 also adds structured compound B-tree definitions and streaming JSONL/WAL migration paths. These retain the caller's ACL/RLS and write-fence checks; no general view-DML translation or multi-primary replication is provided. Performance results are workload-specific, and only PostgreSQL 18.7 on Linux x86-64 is validated upstream.

Quiesce traffic, install matching library/SQL files and recycle backends that loaded older code, then:

```sql
ALTER EXTENSION pg_splitjson UPDATE TO '0.4.0';
SELECT splitjson.check_all(true);
```

The formal upgrade preserves existing API OIDs/grants, revision tokens and cold bytes. New APIs need explicit grants through `splitjson.grant_access`; existing roles do not automatically receive them. Restores, PITR and migration leases retain the runbook's reinitialization and recovery requirements.

### Atomic Batch Upsert in 0.5.0

`splitjson.upsert_rows(regclass,jsonb)` accepts up to 1,000 distinct bigint IDs and 16 MiB of serialized JSONB. Every item supplies a full document; omitted business columns use defaults on insert and retain existing values on conflict. IDs are processed in ascending order, but results follow input order. Permission, row-security, type or constraint errors roll back the whole call.

Install matching files, reconnect sessions that loaded an older library, update the extension to SQL 0.5.0 and run `splitjson.check_all(true)` in the maintenance transaction. Grant the new API through `splitjson.grant_access(...,'write')`. The verified reference platform is PostgreSQL 18.7 on Linux x86_64.
