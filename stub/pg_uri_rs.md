## Usage

Sources:

- [README.md](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/README.md)
- [pg_uri_rs.control](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/pg_uri_rs.control)
- [Cargo.toml](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/Cargo.toml)
- [src/uri.rs](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/src/uri.rs)

`pg_uri_rs` validates URI syntax at input and adds a sortable `uri` type on PostgreSQL 18 and 19. Once the server files are installed, a role with `CREATE` on the database can enable this trusted extension without a restart.

```sql
CREATE EXTENSION pg_uri_rs;
SELECT uri_host(u) AS host, uri_normalize(u) AS normalized
FROM (VALUES ('http://example.org:80/docs'::uri)) AS links(u);
```

`uri_host` extracts the host name. `uri_normalize` removes the default HTTP port, yielding `http://example.org/docs`. Both functions are parallel safe.

This Rust port shares type and function names with the `uri` extension. Avoid installing both into the same schema. Check normalization and empty paths before migrating stored values or unique keys.
