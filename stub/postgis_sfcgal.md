## Usage

Sources:

- [PostGIS 3.7.1 release](https://postgis.net/2026/12/PostGIS-Patch-Releases/)
- [PostGIS 3.7 SFCGAL reference](https://postgis.net/docs/manual-3.7/reference_sfcgal.html)
- [PostGIS 3.7.1 extension control](https://github.com/postgis/postgis/blob/3.7.1/extensions/postgis_sfcgal/postgis_sfcgal.control.in)
- [Extrude a geometry](https://postgis.net/docs/manual-3.7/CG_Extrude.html)
- [Calculate volume](https://postgis.net/docs/manual-3.7/CG_Volume.html)

`postgis_sfcgal` adds SFCGAL geometry operations to `postgis`, including extrusion, 3D intersection and volume. Install the SFCGAL-enabled module for the PostgreSQL instance before enabling it in a database.

### Enable and identify the library

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION postgis_sfcgal;
SELECT postgis_sfcgal_version();
```

### Extrude a footprint and measure the solid

The example extrudes a unit square by ten coordinate units. `CG_MakeSolid` marks the closed shell as a solid for `CG_Volume`. Use a common Cartesian coordinate system and consistent units across all three axes.

```sql
WITH footprint AS (
    SELECT ST_GeomFromText('POLYGON((0 0,1 0,1 1,0 1,0 0))') AS geom
)
SELECT CG_Volume(CG_MakeSolid(CG_Extrude(geom, 0, 0, 10))) AS volume
FROM footprint;
```

### Other operations

Use `CG_3DIntersection`, `CG_3DDifference` and `CG_3DUnion` for 3D overlays. `CG_Tesselate` triangulates a surface and `CG_StraightSkeleton` computes a polygon's straight skeleton. The 3.7 manual lists the older SFCGAL aliases with the `ST_` prefix as deprecated. Use the documented `CG_` names for new SFCGAL queries.
