## Usage

Sources:

- [hypopg--1.4.5--1.4.6.sql](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/hypopg--1.4.5--1.4.6.sql)
- [HypoPG SQL](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/hypopg--1.4.6.sql)
- [README.md](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/README.md)
- [hypopg.control](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/hypopg.control)
- [CHANGELOG.md](https://api.pgxn.org/src/hypopg/hypopg-1.4.6/CHANGELOG.md)


HypoPG lets you create hypothetical (virtual) indexes that exist only in the current session and are considered by `EXPLAIN` (without `ANALYZE`) for query planning. This enables testing the impact of indexes without the cost of actually creating them.

### Functions

| Function | Description |
|----------|-------------|
| `hypopg_create_index(query text)` | Create a hypothetical index using CREATE INDEX syntax |
| `hypopg_list_indexes` | List all hypothetical indexes in the session |
| `hypopg_drop_index(oid)` | Drop a specific hypothetical index by OID |
| `hypopg_reset()` | Drop all hypothetical indexes |
| `hypopg()` | Return hypothetical indexes in pg_index-like format |

### Workflow

Create a test table and check the baseline plan:

```sql
CREATE EXTENSION hypopg;
CREATE TABLE hypo AS SELECT id, 'line ' || id AS val FROM generate_series(1, 10000) id;
ANALYZE hypo;
EXPLAIN SELECT * FROM hypo WHERE id = 1;
-- Seq Scan on hypo (cost=0.00..170.00 rows=1 width=15)
```

Create a hypothetical index:

```sql
SELECT * FROM hypopg_create_index('CREATE INDEX ON hypo (id)');
--  indexrelid |      indexname
-- ------------+----------------------
--       13543 | <13543>btree_hypo_id
```

Check the plan with the hypothetical index:

```sql
EXPLAIN SELECT * FROM hypo WHERE id = 1;
-- Index Scan using <13543>btree_hypo_id on hypo (cost=0.04..8.06 rows=1 width=15)
```

List and manage hypothetical indexes:

```sql
SELECT * FROM hypopg_list_indexes;
SELECT * FROM hypopg_drop_index(13543);
SELECT * FROM hypopg_reset();
```

### Limitations

- Only `EXPLAIN` without `ANALYZE` will consider hypothetical indexes
- Hypothetical indexes exist only in the current backend session
- Other concurrent connections are not affected
- Index names and some CREATE INDEX options are ignored


### 1.4.4 and Upgrade Boundaries

Upstream 1.4.4 fixes hypothetical index naming for large OIDs, dependent-object invalidation, INCLUDE-column limits and failed EXPLAIN state, with additional PostgreSQL 19 compatibility fixes. Hypothetical indexes remain local to one backend and affect EXPLAIN without ANALYZE. Use the versioned SQL upgrade path for the installed version. Reconnect or reset the backend to discard hypothetical state. This upstream release does not assert a matching packaged build.

### 1.4.5 Fixes

HypoPG 1.4.5 fixes hypothetical-index estimates and crashes involving relation identifiers. The distribution contains a SQL upgrade path from 1.4.4. Keep hypothetical state and EXPLAIN tests in one backend, without ANALYZE.

### Upgrade to 1.4.6

With 1.4.6, `DISCARD ALL` also clears the current session's hypothetical indexes. The release fixes size estimation and access checks. Install matching library and SQL files, reconnect sessions using the previous library and apply `ALTER EXTENSION hypopg UPDATE TO '1.4.6'` from 1.4.5. Confirm the packaged version before using this path.
