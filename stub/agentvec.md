## Usage

Sources:

- [README.md](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/README.md)
- [agentvec.control](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/agentvec/agentvec.control)
- [lib.rs](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/agentvec/src/lib.rs)
- [agentvec.md](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/docs/agentvec.md)
- [Cargo.toml](https://github.com/kr1nhw/AgentVector/blob/4214d3f546f2658c50d4ff20838479f1d1f04149/agentvec/Cargo.toml)

`agentvec` is an approximate nearest-neighbor index for frequently updated vector collections. New vectors are searchable before they are merged into compressed segments. Install pgvector and the matching extension build for PostgreSQL 14–18. Create both extensions as a superuser in a test database.

```sql
CREATE EXTENSION vector;
CREATE EXTENSION agentvec;
CREATE TABLE items (id bigint PRIMARY KEY, embedding vector(768));
CREATE INDEX items_vec_idx ON items USING agentvec (embedding vector_l2_ops);
INSERT INTO items VALUES (1, array_fill(1::real, ARRAY[768])::vector);
SELECT id FROM items ORDER BY embedding <-> array_fill(1::real, ARRAY[768])::vector LIMIT 10;
```

The example uses L2 distance. Test recall against an exact scan and inspect plans on representative data. A small table may use a sequential scan. Normal logged tables need no preload. For recovery of indexes on `UNLOGGED` tables, upstream requires `agentvec-0.1.0` in `shared_preload_libraries` and a restart. The Neon build has a separate ABI and additionally needs `neon_rmgr` for that recovery path.
