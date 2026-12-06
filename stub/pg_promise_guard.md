## Usage

Sources:

- [CHANGELOG 0.2.12](https://github.com/Manuelreyesbravo/pg_promise_guard/blob/v0.2.12/CHANGELOG.md)
- [pg_promise_guard--0.2.11--0.2.12.sql](https://github.com/Manuelreyesbravo/pg_promise_guard/blob/v0.2.12/pg_promise_guard--0.2.11--0.2.12.sql)
- [README.md](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/README.md)
- [pg_promise_guard.control](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/pg_promise_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/CHANGELOG.md)
- [pg_promise_guard--0.2.10--0.2.11.sql](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/pg_promise_guard--0.2.10--0.2.11.sql)

`pg_promise_guard` 0.2.11 scans system catalogs for declared guarantees that are no longer fully enforced. It optionally uses `pg_living_assertions` 0.5.6 or later for `watch()`, uses pure SQL and needs no preload.

### Core Workflow

```sql
CREATE EXTENSION pg_promise_guard;

SELECT * FROM promise_guard.promise_breaks;
SELECT promise_guard.promises_kept();
SELECT promise_guard.promises_kept('app');
SELECT * FROM promise_guard.check_promises('app');
```

```sql
CREATE EXTENSION pg_living_assertions;
SELECT promise_guard.watch('public');
SELECT * FROM living_assertions.status;
```

### 0.2.10 Dependency Boundary

Version 0.2.10 makes `pg_living_assertions` optional at installation time. Ordinary catalog checks work without it; `promise_guard.watch()` reports a clear dependency error until it is installed. Monitoring roles may still use the checks under the documented grants. Existing installations retain the dependency recorded when they were created.

### Operational Boundaries

`promise_guard.check_promises()` returns breaches and gaps; `promise_guard.promises_kept()` is false only for breaches, and `promise_guard.watch()` records the verdict in living assertions. Only READ COMMITTED is accepted, and nonexistent schemas raise errors. Disabled triggers, unenforced constraints and inactive policies/rules can be breaches. Replica-only triggers, unvalidated history and a ready-but-invalid unique index can be gaps; failed indexes that accept duplicates remain breaches. Only objects of superuser-owned extensions are excluded. Old watches from before 0.2.7 should be retired and recreated to adopt catalog-first name resolution. The scan does not prove physical integrity or audit all privileges. The 0.2.11 source documents tests on PostgreSQL 11–19. Current Apache-2.0 licensing starts at 0.2.3.

### Current Compatibility

Version 0.2.11 updates documentation and tested compatibility without changing SQL objects. Upstream records PostgreSQL 11–19 coverage. The supplied 0.2.10-to-0.2.11 SQL update advances the extension version only; keep the earlier role and dependency requirements above.

### Upgrading to 0.2.12

Upstream 0.2.12 refines `promises_kept()` for invalid unique indexes on partitioned tables and for invalid indexes whose key a valid unique index already enforces. Consumers that filter by finding type should also recognize `disabled_constraint_trigger`.

```sql
ALTER EXTENSION pg_promise_guard UPDATE TO '0.2.12';
```
