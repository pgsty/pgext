## Usage

Sources:

- [PostGIS 3.7.1 release](https://postgis.net/2026/12/PostGIS-Patch-Releases/)
- [PostGIS 3.7 raster functions](https://postgis.net/docs/manual-3.7/RT_reference.html)
- [PostGIS 3.7.1 extension control](https://github.com/postgis/postgis/blob/3.7.1/extensions/postgis_raster/postgis_raster.control.in)
- [Raster loading and storage](https://postgis.net/docs/manual-3.7/using_raster_dataman.html)
- [Upstream raster reclassification fix](https://github.com/postgis/postgis/commit/ab5b0255a487b5859db3ce94636f46446158b379)
- [Upstream raster string handling fix](https://github.com/postgis/postgis/commit/54ee375b4d06d713d9524e9493a30f36eeac091d)

`postgis_raster` adds the `raster` type and SQL operations on gridded data. It depends on `postgis` and uses GDAL for raster input and output.

### Load a GeoTIFF

Connect to the destination database as an administrator to enable both extensions. This example uses a file already in EPSG:4326.

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION postgis_raster;
SELECT PostGIS_GDAL_Version();
```

```bash
raster2pgsql -s 4326 -t 100x100 -I -C -M elevation.tif public.dem | psql -X -v ON_ERROR_STOP=1 -d mydb
```

`raster2pgsql` writes SQL to standard output. The command creates a table of 100-by-100-pixel tiles, adds a spatial index and raster constraints, and analyzes the table. The SRID flag labels the input coordinates. Reproject the source first if its coordinates use a different system.

### Inspect pixels and statistics

```sql
SELECT rid, ST_Width(rast), ST_Height(rast), ST_NumBands(rast), ST_SRID(rast)
FROM public.dem ORDER BY rid LIMIT 5;

WITH sample AS (SELECT ST_SetSRID(ST_MakePoint(-73.985, 40.748), 4326) AS geom)
SELECT d.rid, ST_Value(d.rast, 1, s.geom) AS elevation
FROM public.dem AS d CROSS JOIN sample AS s
WHERE ST_Intersects(d.rast, s.geom);

SELECT rid, (ST_SummaryStats(rast, 1, true)).* FROM public.dem ORDER BY rid LIMIT 1;
```

The point and raster must have the same SRID. The statistics query skips NoData values and summarizes one tile. Use `ST_SummaryStatsAgg` for statistics over multiple tiles. `ST_Clip` crops a raster to a geometry, `ST_MapAlgebra` computes new pixel values, and `ST_AsGDALRaster` exports through an enabled GDAL driver.

### Maintenance

For deployments on the 3.7.0 line, verify that the installed raster library includes the upstream fixes for CVE-2026-144604 and CVE-2026-144605. Distributions can backport both fixes while retaining SQL version 3.7.0. Check the supplier's package revision or security notice when planning an update.
