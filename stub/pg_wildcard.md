## Usage

Sources:

- [pg_wildcard/README.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/README.md)
- [pg_wildcard/pg_wildcard.control](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/pg_wildcard.control)
- [pg_wildcard/Cargo.toml](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/Cargo.toml)
- [docs/sql-api.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/docs/sql-api.md)
- [docs/fdw.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/docs/fdw.md)
- [docs/operations.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/docs/operations.md)
- [pg_wildcard/sql/pg_wildcard--0.2.3--0.2.4.sql](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/sql/pg_wildcard--0.2.3--0.2.4.sql)

`pg_wildcard` 0.2.4 searches telemetry with wildcard and regular expressions. The default PostgreSQL 19 build uses Quickwit to find candidates and PostgreSQL to recheck the original messages. Enable `antalya` for ClickHouse SQL generation and the read-only `wildcard_fdw`.

### Local String Search

A superuser installs this untrusted, non-relocatable extension. No shared preload or server restart is documented for ordinary use.

```sql
CREATE EXTENSION pg_wildcard;
SELECT wc_match('https://example.org/admin', '*/admin', 'raw');
SELECT wc_match('GET /%77p-ADMIN/a.PHP', '*/wp-admin/*.php', 'decoded');
SELECT * FROM wc_indicator('hxxps://Login.Evil[.]com/');
SELECT wc_explain('*/wp-admin/*.php', 'wildcard', 'decoded');
```

Views include `raw`, `lower`, `decoded`, `revdomain` and `winpath`. `wc_match`, `wc_like` and `wc_regex` match text; `wc_regex_bytes` handles bytes. `wc_url_decode` preserves decoded bytes, while `wc_view` produces display text. `wc_explain` describes conservative candidates; an exact predicate must still decide the match. Regex semantics follow the supported RE2 dialect.

### Remote Queries and Lake Metadata

`wc_ch_predicate` and related helpers return SQL for the caller to execute. Their optional filter expressions are trusted SQL fragments. `wc_lake_index`, `wc_lake_file` and `wc_lake_gram` hold imported pruning metadata; candidate files always require an exact recheck, and missing coverage must widen the scan.

`wildcard_fdw` requires an Antalya endpoint, a user mapping with `bearer_token`, compatible scalar columns and a UTF-8 PostgreSQL database. Generic ClickHouse HTTP availability is insufficient. The mapping principal needs source access and the documented query-completion evidence, normally from `system.query_log`. Protect mapping credentials and refresh tokens separately.

The wrapper pushes supported predicates but retains local checks. Joins and aggregates stay local; foreign tables have no local PostgreSQL index. Unsupported collation or query shapes limit pushdown. A late remote or completion error fails the statement even after some rows have been streamed.

### Resource Limits and Upgrades

`pg_wildcard.matcher_cache_entries` and `pg_wildcard.matcher_cache_kb` bound retained patterns per backend; `wc_matcher_cache_stats()` reports this cache. These limits do not cap total backend memory.

Upgrading from 0.2.0–0.2.3 requires preserving the Antalya functions. Install the matching files with `--features antalya` on PostgreSQL 19 or `--no-default-features --features pg18,quickwit-native,antalya` on PostgreSQL 18. Reconnect and run the following commands.

```sql
ALTER EXTENSION pg_wildcard UPDATE TO '0.2.4';
SELECT wc_backend_enabled('antalya'), wc_backend_enabled('quickwit');
```

Check that both backends are enabled before using existing foreign tables.

Optional batching and staged sweeps run outside the FDW; callers own execution, admission limits and cleanup. The FDW does not automatically parallelize queries, and compression is not exposed as a production FDW option.
