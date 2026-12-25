## Usage

Sources:

- [README.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/README.md)
- [warren_snail_pg.control](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/warren_snail_pg.control)
- [lib.rs](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/src/lib.rs)
- [CHANGELOG.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/CHANGELOG.md)
- [Cargo.toml](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/Cargo.toml)

`warren_snail_pg` lets PostgreSQL 16–19 on Linux query a Warren Snail file in place. Use a trusted file readable by the server. Create the extension as a superuser. Naming a file requires superuser privileges or `pg_read_server_files`. This example assumes an existing shop file with ordinary PostgreSQL types and an orders table.

```sql
CREATE EXTENSION warren_snail_pg;
CREATE SERVER shop FOREIGN DATA WRAPPER warren_snail
  OPTIONS (file '/srv/snails/shop.snail');
CREATE SCHEMA shop;
IMPORT FOREIGN SCHEMA shop FROM SERVER shop INTO shop;
SELECT order_id, total FROM shop.orders LIMIT 5;
```

For custom objects, inspect the statements returned by `warren_snail_types` and `warren_snail_functions` before applying them in that order ahead of import. Read access needs no preload. Writes require `warren_snail_pg` in `shared_preload_libraries` and a restart. Keep the library preloaded as long as recovery may replay its WAL records. Ensure each standby has the corresponding file at the same path.
