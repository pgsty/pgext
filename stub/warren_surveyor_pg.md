## Usage

Sources:

- [README.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/README.md)
- [warren_surveyor_pg.control](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/warren_surveyor_pg.control)
- [lib.rs](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/src/lib.rs)
- [CHANGELOG.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/CHANGELOG.md)
- [warren_surveyor_pg--0.1.1--0.2.0.sql](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/sql/warren_surveyor_pg--0.1.1--0.2.0.sql)
- [NOTICE](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/NOTICE)
- [Cargo.toml](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/Cargo.toml)

`warren_surveyor_pg` 0.2.0 provides the `surveyor` index access method. Its marker indexes hold no user data and are never scanned by query plans; planner hooks inspect existing indexes to improve estimates. It also installs the bundled query-respelling hook.

### Core Workflow

```sql
CREATE EXTENSION warren_surveyor_pg;
LOAD 'warren_surveyor_pg';
CREATE TABLE survey_demo (id bigint PRIMARY KEY, value text);
CREATE INDEX ON survey_demo USING surveyor (id);
ANALYZE survey_demo;
EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM survey_demo WHERE id = 42;
```

### Operational Boundaries

Create a marker index on the table’s unique key, keep the real B-tree/GIN/GiST indexes, and analyze the table. Load the library before planning in every participating session; the example uses `LOAD` for the current session. Session preload can enable it for later connections without a server-wide restart. Installation requires a superuser.

Version 0.2.0 supports PostgreSQL 14–19. The older branches require at least 14.19, 15.14, 16.10 or 17.6. The planner can now examine hash, SP-GiST and BRIN indexes as well. Check planning time, buffer reads, row estimates and query results on a representative workload.

Install the new library and run `ALTER EXTENSION warren_surveyor_pg UPDATE TO '0.2.0'`. The migration from 0.1.1 updates the version without changing SQL objects. Open new sessions to load the new code. Restart the server if the library is in `shared_preload_libraries`. The project now offers MIT or Apache 2.0 terms. Earlier releases retain their GPL terms.

On PostgreSQL 14 and 15, changing a column named by a surveyor index prevents a HOT update. This restriction is lifted on 16 and later. A superuser can lower the planning read budget with `warren_surveyor_pg.planning_read_limit`.
