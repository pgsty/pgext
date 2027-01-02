## Usage

Sources:

- [README.md](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/README.md)
- [pg_uri_rs.control](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/pg_uri_rs.control)
- [Cargo.toml](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/Cargo.toml)
- [src/uri.rs](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/src/uri.rs)
- [docs/upgrading.md](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/docs/upgrading.md)
- [sql/pg_uri_rs--1.0.0--1.0.1.sql](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/sql/pg_uri_rs--1.0.0--1.0.1.sql)
- [sql/pg_uri_rs--1.0.1--2.0.0.sql](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/sql/pg_uri_rs--1.0.1--2.0.0.sql)

`pg_uri_rs` validates URI syntax at input and adds a sortable `uri` type on PostgreSQL 18 and 19. Once the server files are installed, a role with `CREATE` on the database can enable this trusted extension without a restart.

```sql
CREATE EXTENSION pg_uri_rs;
SELECT uri_host(u) AS host, uri_normalize(u) AS normalized
FROM (VALUES ('http://example.org:80/docs'::uri)) AS links(u);
```

`uri_host` extracts the host name. `uri_normalize` removes the default HTTP port, yielding `http://example.org/docs`. Both functions are parallel safe.

This Rust port shares type and function names with the `uri` extension. Avoid installing both into the same schema. Check normalization and empty paths before migrating stored values or unique keys.

### Repeated query parameters in 1.0.0

The upgrade replaces the old one-argument `uri_query_json` function. Review dependent views before `ALTER EXTENSION pg_uri_rs UPDATE`. The default keeps the last value for each key. Use `multi_value => true` to keep all values in order, including single values as arrays.

```sql
SELECT uri_query_json('https://example.org/?k=a&k=b'::uri, multi_value => true);
```

### Upgrading to 2.0.0

Version 2.0.0 changes how `uri` values sort. Inventory all B-tree indexes that use the old ordering, including expression, multicolumn and constraint-backed indexes. Plan for locks and extra disk space. Stop traffic before replacing the library. Install the matching SQL files, apply `ALTER EXTENSION pg_uri_rs UPDATE TO '2.0.0'` and use `REINDEX` on every affected index with the new library before resuming queries.

`uri_port_text` returns the port as text even when it exceeds the integer range. `uri_unescape` now preserves literal line breaks. With `break_conversion => true`, percent-encoded line breaks become CRLF.
