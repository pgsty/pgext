## Usage

Sources:

- [Release 0.1.1](https://github.com/Duoquote/geotini/releases/tag/postgres-v0.1.1)
- [README.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/CHANGELOG.md)
- [LICENSE](https://api.pgxn.org/src/geotini/geotini-0.1.1/LICENSE)
- [PGXN](https://pgxn.org/dist/geotini/0.1.1/)
- [Control](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/postgis/geotini_postgis.control)
- [SQL definitions](https://api.pgxn.org/src/geotini/geotini-0.1.1/plpgsql/geotini_postgis.sql)
- [SQL installer](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/postgis/install.sh)
- [Upgrade](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/postgis/geotini_postgis--0.1.0--0.1.1.sql)

`geotini_postgis` 0.1.1 adds PostGIS geometry overloads in the fixed `geotini` schema. It requires `geotini` and `postgis`, and supports PostgreSQL 13–19 through the native Geotini release. The control sets `superuser=false`. The installer still needs the privileges to create functions in that schema. It loads no additional library and needs no preload or restart.

### Convert Geometries

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION geotini;
CREATE EXTENSION geotini_postgis;
WITH encoded AS (
  SELECT geotini.geotini_encode(
    ST_SetSRID(ST_MakePoint(13.40495, 52.52001), 4326), 6) AS value
)
SELECT value, ST_AsText(geotini.geotini_decode_geometry(value, 4326))
FROM encoded;
```

`geotini_encode` accepts a PostGIS `geometry` and encodes its coordinates through WKB, including supported Z and M values. `geotini_decode_geometry` returns a geometry and assigns SRID 4326 by default. Use `geotini_encode_value` and `geotini_decode_geometry_value` for binary `bytea`. Encoder `checksum` accepts `none`, `short`, or `full`.

Encoding drops SRID, and decoding assigns SRID without transforming coordinates. Call `ST_Transform` first when coordinates must change. The SQL installer resolves the PostGIS schema from the installed extension. The wrappers are immutable, strict and parallel safe and can be used in expression indexes.

### Limits and Upgrades

The codec supports GeoJSON-compatible geometry types. Curves, surfaces, TINs and inconsistent dimensions are invalid. Use `max_length` and `max_positions` to bound decoding. Invalid strings raise SQLSTATE `22P02`.

Once the 0.1.1 extension files are installed, update `geotini` first and run `ALTER EXTENSION geotini_postgis UPDATE`. The upgrade preserves the SQL API and the encoded format.
