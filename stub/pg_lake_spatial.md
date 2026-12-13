## Usage

Sources:

- [pg_lake_spatial.control](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.4/pg_lake_spatial/pg_lake_spatial.control)
- [docs/spatial.md](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.4/docs/spatial.md)
- [pgduck_server](https://github.com/Snowflake-Labs/pg_lake/blob/v3.7.4/pgduck_server/README.md)

`pg_lake_spatial` connects `pg_lake` analytics tables to PostGIS geometry and DuckDB spatial/GDAL readers. It can infer schemas from spatial files, query remote GeoParquet or GeoJSON directly, and load supported files into regular analytics tables. It requires both `pg_lake` and `postgis`.

For PostgreSQL 16–19, release 3.7.4 packages the spatial module separately as `pg_lake_spatial_N` (RPM) or `postgresql-N-pg-lake-spatial` (DEB). Replace N with the PostgreSQL major. It depends on the same upstream version of the main package and on PostGIS. The SQL version is 3.7.

Add `pg_extension_base` to `shared_preload_libraries` and restart PostgreSQL. Start the matching `pgduck_server`. For offline operation, populate the server’s extension cache with `spatial.duckdb_extension` for its DuckDB version and platform. The spatial subpackage does not bundle this plugin.

### Core Workflow

Create the dependency chain, then define a foreign table whose columns are inferred from a remote file:

```sql
CREATE EXTENSION IF NOT EXISTS pg_extension_updater CASCADE;
CREATE EXTENSION IF NOT EXISTS pg_lake CASCADE;
CREATE EXTENSION pg_lake_spatial CASCADE;

CREATE FOREIGN TABLE world ()
SERVER pg_lake
OPTIONS (path 's3://my-bucket/world.parquet');

SELECT ST_GeometryType(geom), count(*)
FROM world
GROUP BY 1;
```

For a persisted copy, create a regular analytics table with `load_from = '...'` or use `COPY` as described by `pg_lake`. For GDAL-supported archives, set the documented `format 'gdal'` and, where needed, `zip_path` options.

### Formats and Execution

The extension covers GeoParquet, GeoJSON/GeoJSONSeq, WKB/WKT, and formats readable through GDAL. Spatial expressions that DuckDB can execute are pushed into the analytics engine; unsupported or semantically incompatible operations fall back to PostGIS in PostgreSQL.

### Caveats

GeoParquet support currently expects WKB geometry. GDAL assets may be downloaded and cached, so remote access needs working network/object-store credentials and predictable cache storage. Writing through GDAL is not supported. Analytics tables can report SRID `0`; clients such as QGIS may need an explicit SRID assignment.

Spatial pushdown is incomplete. A fallback to PostGIS is correct but can add transfer and execution overhead, and joins between unlike table types can be less efficient. Verify plans and results for every important function, keep both dependencies at compatible versions, and benchmark with representative file sizes and coordinate systems.
