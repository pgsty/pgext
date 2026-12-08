## Usage

Sources:

- [Version 0.2.0](https://github.com/lingguang-ai/pg_gse/releases/tag/v0.2.0)
- [README.md](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/README.md)
- [Cargo.toml](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/Cargo.toml)
- [pg_gse.control](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/pg_gse.control)
- [lib.rs](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/src/lib.rs)
- [CHANGELOG.md](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/CHANGELOG.md)

`pg_gse` 0.2.0 adds a native Rust tokenizer for Chinese and multilingual text. It provides a PostgreSQL text-search parser and configuration, with optional BM25 integration through `pg_textsearch`. Upstream source supports PostgreSQL 15–19.

### Tokenize and Search

```sql
CREATE EXTENSION pg_gse;
SELECT * FROM gse_tokenize('我爱自然语言处理', 'precise');
SELECT to_tsvector('public.gse_chinese', '自然语言处理');
```

### Dictionaries and Preload

Install as a superuser. The `gse` parser and `gse_chinese` configuration work without preloading `pg_gse`. Use `pg_gse.t2s` for Traditional-to-Simplified normalization in search. Changes to `pg_gse_custom_word` and `pg_gse_stop_word` become visible to other sessions after commit through invalidation; optional preloading enables the shared-memory path. Reserve writes to these tables for vocabulary maintainers.

For BM25, follow `pg_textsearch`'s own preload and restart requirements. Use an explicit schema name for the configuration if the extension objects are outside the search path.
