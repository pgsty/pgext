## Usage

Sources:

- [README.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/README.md)
- [pg_cubelet.control](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/pg_cubelet/pg_cubelet.control)
- [Cargo.toml](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/pg_cubelet/Cargo.toml)
- [schema.sql](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/pg_cubelet/sql/schema.sql)
- [reference.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/docs/reference.md)
- [CHANGELOG.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/CHANGELOG.md)
- [runbook.md](https://github.com/jtorhoff/pg_cubelet/blob/8bd64bfa31169b07a00fb81164cf6eb384383c1f/docs/runbook.md)

`pg_cubelet` is a PostgreSQL 19 development fork of `pg_pinecone` for local vector search. It clusters rows, scores compressed RaBitQ codes and reranks candidates using the original vectors. Version 0.1.0 is unreleased. Use a test database. Install both libraries for the correct server major and enable the extensions as a superuser.

```sql
CREATE EXTENSION vector;
CREATE EXTENSION pg_cubelet;
CREATE TABLE items (id bigint PRIMARY KEY, embedding vector(3));
INSERT INTO items VALUES (1, '[1,2,3]'), (2, '[4,5,6]'), (3, '[7,8,9]');
SELECT cubelet.create_index('items', 'embedding');
SELECT id FROM items ORDER BY embedding <=> '[1,2,4]' LIMIT 2;
SELECT * FROM cubelet.doctor();
```

The example uses cosine distance. A small table may still get a sequential scan. Measure recall against an exact scan on representative data. When the distribution changes, `cubelet.recalibrate` accepts the index name and adjusts the probe count without rebuilding the lists.

Only the optional maintenance worker needs `pg_cubelet` in `shared_preload_libraries` and a server restart. Check `cubelet.index_format` before upgrading. Build a new index when moving from the original access method.
