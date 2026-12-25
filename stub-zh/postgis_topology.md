## 用法

来源：

- [PostGIS 3.7.1 发布说明](https://postgis.net/2026/12/PostGIS-Patch-Releases/)
- [PostGIS 3.7 拓扑参考](https://postgis.net/docs/manual-3.7/Topology.html)
- [PostGIS 3.7.1 控制文件](https://github.com/postgis/postgis/blob/3.7.1/extensions/postgis_topology/postgis_topology.control.in)
- [从几何对象构建拓扑](https://postgis.net/docs/manual-3.7/toTopoGeom.html)
- [查询拓扑图层](https://postgis.net/docs/manual-3.7/FindLayer.html)

`postgis_topology` 把共享边界存为节点、边和面。`TopoGeometry` 引用这些基元，相邻多边形可以共用一条边。扩展依赖 `postgis`，管理对象位于 `topology` 模式。

### 创建拓扑

以管理员身份在数据库中启用两个扩展，再创建命名拓扑。每个拓扑有独立的模式、空间参考标识和容差。此例使用 SRID 4326，容差的单位为度。

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION postgis_topology;
SELECT topology.CreateTopology('city_topo', 4326, 0.00001);
```

### 注册图层并写入几何对象

先注册业务表的拓扑列，查出分配给它的图层 ID，再转换与拓扑使用同一 SRID 的多边形。`topology.toTopoGeom` 会尽量复用已有基元，并按需创建新基元。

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

### 查看与验证

每条有向边都记录左右两侧的面。编号为零的是无界外部面。`topology.ValidateTopology` 为发现的每个问题返回一行。

```sql
SELECT node_id, ST_AsText(geom) FROM city_topo.node;
SELECT edge_id, left_face, right_face FROM city_topo.edge_data;
SELECT face_id, ST_AsText(topology.ST_GetFaceGeometry('city_topo', face_id))
FROM city_topo.face WHERE face_id <> 0;
SELECT * FROM topology.ValidateTopology('city_topo');
```
