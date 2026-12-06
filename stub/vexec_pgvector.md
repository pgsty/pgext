## Usage

Sources:

- [modules/vexec_pgvector/vexec_pgvector--1.0--1.1.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/vexec_pgvector--1.0--1.1.sql)

- [modules/vexec_pgvector/README.md](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/README.md)
- [modules/vexec_pgvector/vexec_pgvector--1.0.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/vexec_pgvector--1.0.sql)
- [README.md](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/README.md)
- [modules/vexec_pgvector/vexec_pgvector.control](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/vexec_pgvector.control)

`vexec_pgvector` is a PostgreSQL 19 companion to the `vexec` vectorized executor. It registers declarations for the underlying extension’s functions so batch execution can reuse their behavior.

### Core Workflow

```ini
shared_preload_libraries = 'vexec,vexec_pgvector'
vexec.mode = auto
```

```sql
SELECT * FROM vexec_pgvector.declarations();
SELECT * FROM vexec.declared_calls();
```

### Operational Boundaries

Preload both `vexec` and `vexec_pgvector` on every participating server and restart; preload order is unrestricted. `vexec.mode` must enable vector execution. `CREATE EXTENSION vexec_pgvector` is optional inspection support and requires the underlying `vector` extension; it does not activate hooks. `vexec.declared_calls()` shows the bound calls. A superuser creates the non-relocatable SQL objects.

The pack binds only pgvector 0.8.6 and 0.8.7. Other versions run without pack acceleration. It calls pgvector functions through fmgr and checks matching dimensions; erroring rows fall back to PostgreSQL evaluation. It is not a new vector index method.

### Version 1.1 Batch Search

Version1.1 adds `vexec_pgvector.batch_topk` for exact L2 nearest neighbors over a candidate relation, accepting vector or halfvec arrays. It returns query subscripts, integer candidate IDs and distances, with ties ordered by ID and NULL candidates/IDs skipped. The scan uses caller privileges and row visibility; it does not add an ANN index. Existing installations have a1.0-to1.1 upgrade script.
