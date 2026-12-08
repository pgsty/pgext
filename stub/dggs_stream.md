## Usage

Sources:

- [Release](https://github.com/dmuldrew/dggs_stream/releases/tag/v0.8.0)
- [PostgreSQL guide](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/docs/engines/postgresql.md)
- [Control](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/crates/dggs-stream-pg/dggs_stream.control)
- [SQL](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/crates/dggs-stream-pg/sql/dggs_stream--0.8.0.sql)
- [License](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/LICENSE)

`dggs_stream` 0.8.0 aggregates GeoTIFF pixels into H3, A5, S2 or HEALPix grid cells. The native Rust library uses PostgreSQL's function-manager ABI and supports PostgreSQL 13–18 on little-endian 64-bit systems. Install files built for the server major and enable it as a superuser. It needs no preload or restart.

### Aggregate a Raster

```sql
CREATE EXTENSION dggs_stream;

SELECT h3_hex, mean, count, min, max
FROM h3_raster_continuous_aggregate('/data/elevation.tif', 8);
```

The file is read by the server. The raster functions are granted to `pg_read_server_files` and revoked from `PUBLIC`. Use inputs available to the database server and grant access only to the appropriate roles. `h3_raster_continuous_aggregate` returns per-cell statistics at one resolution. `h3_raster_categorical_aggregate` returns class statistics. The grid-specific functions also support bounding boxes, input CRS and nodata options.

### Migration

`raster_h3` is the historical extension name. The 0.8.0 release ships `dggs_stream`; an `ALTER EXTENSION` upgrade cannot switch the names. Inventory dependent objects and privileges before migrating. Older dumps that reference `raster_h3` still require its original control file, SQL and library at restore time.
