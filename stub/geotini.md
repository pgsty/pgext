## Usage

Sources:

- [Release 0.1.1](https://github.com/Duoquote/geotini/releases/tag/postgres-v0.1.1)
- [README.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/CHANGELOG.md)
- [LICENSE](https://api.pgxn.org/src/geotini/geotini-0.1.1/LICENSE)
- [PGXN](https://pgxn.org/dist/geotini/0.1.1/)
- [Control](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/geotini.control)
- [Cargo.toml](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/Cargo.toml)
- [Upgrade](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/sql/geotini--0.1.0--0.1.1.sql)

`geotini` 0.1.1 encodes geometries as compact URL-safe text or binary values. The native Rust extension supports PostgreSQL 13–19 with pgrx 0.19.5. It uses the fixed `geotini` schema, is marked trusted and needs no preload or restart. Once the extension files are installed, a role with database `CREATE` privilege can enable it.

### Encode and Decode

```sql
CREATE EXTENSION geotini;
SELECT geotini.geotini_version();
WITH encoded AS (
  SELECT geotini.geotini_encode(
    '{"type":"Point","coordinates":[13.40495,52.52001]}'::jsonb,
    "precision" => 6, checksum => 'full') AS value
)
SELECT value, geotini.geotini_decode(value, checksum => true) FROM encoded;
```

`geotini_encode` takes a GeoJSON geometry in `jsonb` or `text`. Use `geotini_try_decode` to return NULL for invalid text, `geotini_encode_wkb` and `geotini_decode_wkb` for WKB, and the `_value` variants for packed `bytea`. GeoJSON coordinates are longitude, latitude. `geotini_encode_line` and `geotini_decode_line` use latitude, longitude rows with optional Z and M values.

`precision` defaults to 5 and accepts 0–15 decimal places. `z_precision` and `m_precision` default to -1 and inherit it. Encoder `checksum` accepts `none`, `short`, or `full`. Use `favor => 'size'` to write canonical strings. The decoder can require a checksum and limit input bytes and positions with `max_length` and `max_positions`.

### Compatibility and Upgrades

The format carries no SRID. Use `geotini_postgis` for PostGIS geometry overloads. Invalid strings raise SQLSTATE `22P02` and invalid encoder inputs raise `22023`. Decoding returns rounded coordinates at the original precision. The plain PL/pgSQL edition shares the schema and names and is installed separately in a different database.

The 0.1.0 to 0.1.1 upgrade keeps the SQL API and format. Install the 0.1.1 files for your server's PostgreSQL major before running `ALTER EXTENSION geotini UPDATE`.
