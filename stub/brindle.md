## Usage

Sources:

- [README.md](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/README.md)
- [brindle.control](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/brindle.control)
- [Cargo.toml](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/Cargo.toml)
- [src/lib.rs](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/src/lib.rs)
- [src/index_am/opclass.rs](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/src/index_am/opclass.rs)
- [CHANGELOG.md](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/CHANGELOG.md)
- [sql/brindle--0.5.0--0.5.1.sql](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/sql/brindle--0.5.0--0.5.1.sql)

`brindle` pushes metadata filters into approximate HNSW traversal. Version 0.5.0 can index `real[]` directly without pgvector. The upstream CI covers PostgreSQL 16 and 17. The extension is experimental. Use a separate evaluation database.

Once the matching server files are installed, a role with `CREATE` on the database can install this trusted extension. No preload or restart is needed.

```sql
CREATE EXTENSION brindle;
CREATE TABLE products (id integer PRIMARY KEY, tenant integer,
                       status text, embedding real[]);
INSERT INTO products VALUES
  (1, 7, 'active', ARRAY[1, 2]::real[]),
  (2, 8, 'active', ARRAY[1, 1]::real[]);
CREATE INDEX products_ann ON products USING brindle (embedding, tenant, status);
SELECT id FROM products
WHERE tenant = 7 AND status = 'active'
ORDER BY embedding <-> ARRAY[1, 1]::real[]
LIMIT 1;
```

Make each filter column an index key after the embedding. A column in `INCLUDE` cannot participate in traversal. Inspect `EXPLAIN` for `Index Cond`. A condition shown only as `Filter` runs after the search. A tiny table may use a sequential scan.

Text, UUID and enum keys support equality inside the index. Dates and timestamps also allow range predicates. Check recall against an exact scan before relying on approximate results. The `brindle_hybrid()` function combines full-text and vector rankings.

### Repeated vectors in 0.5.1

Install the new package, run `ALTER EXTENSION brindle UPDATE` in each affected database and reconnect. Version 0.5.1 fixes missing matches for repeated vectors. Check for groups of more than 30 identical embeddings with the default index settings. If the index was built with `m` below 16, use a threshold of `2 * m` instead. Run `REINDEX` on affected indexes and recheck recall.
