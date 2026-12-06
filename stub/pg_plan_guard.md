## Usage

Sources:

- [CHANGELOG 1.2.0](https://github.com/Manuelreyesbravo/pg_plan_guard/blob/v1.2.0/CHANGELOG.md)
- [pg_plan_guard--1.1.12--1.2.0.sql](https://github.com/Manuelreyesbravo/pg_plan_guard/blob/v1.2.0/pg_plan_guard--1.1.12--1.2.0.sql)
- [README.md](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/README.md)
- [pg_plan_guard.control](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/pg_plan_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/CHANGELOG.md)
- [pg_plan_guard--1.1.10--1.1.11.sql](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/pg_plan_guard--1.1.10--1.1.11.sql)
- [pg_plan_guard--1.1.11--1.1.12.sql](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/pg_plan_guard--1.1.11--1.1.12.sql)

`pg_plan_guard` 1.1.12 records approved PostgreSQL 19 plan-advice text and detects changes when stored queries are replanned. Plan capture loads the PostgreSQL 19 contrib library `pg_plan_advice`. For monitoring roles without superuser privileges, preload the library in `shared_preload_libraries`.

### Core Workflow

```sql
LOAD 'pg_plan_advice';
CREATE EXTENSION pg_plan_guard;

SELECT plan_guard.capture(
    'semantic_search',
    'SELECT id FROM docs ORDER BY embedding <=> ''[1,2,3]'' LIMIT 10',
    'must use the vector index'
);

SELECT * FROM plan_guard.verify();
SELECT * FROM plan_guard.status WHERE state <> 'ok';
```

### Operational Boundaries

`plan_guard.capture()` records a query, its advice, author and search path. `plan_guard.verify()` replans it, and `plan_guard.status` exposes state; `plan_guard.drift_log` records transitions and rejects modification. Planning happens read-only in a rolled-back subtransaction as the captured author, so the checking role must be allowed to assume that role. A baseline from before 1.1.7 has no author and must be captured again; otherwise it returns an error. The installer rejects a pre-created schema owned by an unrelated unprivileged role. Planning can invoke functions, so stored SQL must still be trusted and the baseline reviewed. `plan_guard.watch()` optionally uses `pg_living_assertions` 0.5.6 or later; ordinary capture/verification do not require it. `plan_guard.sync_stash()` additionally needs `pg_stash_advice` preload, restart and a configured stash. Current Apache-2.0 licensing starts at 1.1.3.

### Role Isolation in 1.1.9

Version 1.1.9 plans stored SQL inside a temporary author-owned `SECURITY DEFINER` function when role isolation is needed. A function evaluated by the planner can no longer regain the runner's identity by resetting role or session authorization. The function is created and rolled back inside the read-only planning subtransaction. The author needs database `TEMP` permission when this frame is required; the runner needs authority to act as the author. Missing privileges produce a baseline error. This fixes the role-reset escape in 1.1.7/1.1.8 without turning stored SQL into untrusted input.

### 1.1.11 Compatibility and Dependencies

Version 1.1.11 refuses `CREATE EXTENSION` on PostgreSQL 18 and earlier because `pg_plan_advice` is available only on PostgreSQL 19. The PGXN META metadata treats `pg_plan_advice` as required and `pg_living_assertions` as optional for `watch()`. `sync_stash()` resolves `pg_stash_advice` in the installation schema, and reports a failed action when that companion extension is absent. The current SQL version is 1.1.12; use the supplied upgrade path and reconnect after replacing files.

### 1.1.10 Watch Privileges

Version 1.1.10 revokes `PUBLIC` execution of `plan_guard.watch()`. Grant it explicitly only to trusted operators that may register monitoring work. This does not remove the captured-author isolation, database TEMP or role-assumption requirements of 1.1.9.

### Current Compatibility

Version 1.1.12 updates documentation and tested compatibility without changing SQL objects. Upstream records PostgreSQL 19.0 coverage. The supplied 1.1.11-to-1.1.12 SQL update advances the extension version only; keep the earlier role and dependency requirements above.

### Upgrading to 1.2.0

Upstream 1.2.0 accepts parameterized statements in `capture()` and checks their generic plan in `verify()`. Capture the parameterized form used by the application when it uses prepared statements.

```sql
ALTER EXTENSION pg_plan_guard UPDATE TO '1.2.0';
```
