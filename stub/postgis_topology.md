## Usage

Sources:

- [PostGIS 3.7.1 release](https://postgis.net/2026/12/PostGIS-Patch-Releases/)
- [PostGIS 3.7 topology reference](https://postgis.net/docs/manual-3.7/Topology.html)
- [PostGIS 3.7.1 extension control](https://github.com/postgis/postgis/blob/3.7.1/extensions/postgis_topology/postgis_topology.control.in)
- [Building a topology from geometry](https://postgis.net/docs/manual-3.7/toTopoGeom.html)
- [Layer lookup](https://postgis.net/docs/manual-3.7/FindLayer.html)

`postgis_topology` stores shared boundaries as nodes, edges and faces. A `TopoGeometry` refers to those primitives, so adjacent polygons can share an edge. The extension requires `postgis` and installs its management objects in the `topology` schema.

### Create a topology

As an administrator, enable both extensions in the database and create a named topology. Each topology has its own schema, SRID and tolerance. Here the tolerance is expressed in degrees because the SRID is 4326.

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION postgis_topology;
SELECT topology.CreateTopology('city_topo', 4326, 0.00001);
```

### Register a layer and insert geometry

Register an application column, look up its assigned layer ID and convert a polygon in the topology's SRID. `topology.toTopoGeom` creates any needed primitives and uses existing ones where possible.

```sql
CREATE TABLE public.blocks (name text PRIMARY KEY);
SELECT topology.AddTopoGeometryColumn('city_topo', 'public', 'blocks', 'topo', 'POLYGON');

INSERT INTO public.blocks (name, topo)
SELECT 'Block A', topology.toTopoGeom(
    ST_GeomFromText('POLYGON((-73.99 40.74,-73.98 40.74,-73.98 40.75,-73.99 40.75,-73.99 40.74))', 4326),
    'city_topo', layer_id)
FROM topology.FindLayer('public', 'blocks', 'topo');

SELECT name, ST_AsText(topo::geometry) FROM public.blocks;
```

### Inspect and validate

Each directed edge records its left and right faces. Face zero is the universal face. `topology.ValidateTopology` returns a row for each detected problem.

```sql
SELECT node_id, ST_AsText(geom) FROM city_topo.node;
SELECT edge_id, left_face, right_face FROM city_topo.edge_data;
SELECT face_id, ST_AsText(topology.ST_GetFaceGeometry('city_topo', face_id))
FROM city_topo.face WHERE face_id <> 0;
SELECT * FROM topology.ValidateTopology('city_topo');
```
