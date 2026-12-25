## 用法

来源：

- [PostGIS 3.7.1 发布说明](https://postgis.net/2026/12/PostGIS-Patch-Releases/)
- [PostGIS 3.7 SFCGAL 函数参考](https://postgis.net/docs/manual-3.7/reference_sfcgal.html)
- [PostGIS 3.7.1 控制文件](https://github.com/postgis/postgis/blob/3.7.1/extensions/postgis_sfcgal/postgis_sfcgal.control.in)
- [拉伸几何对象](https://postgis.net/docs/manual-3.7/CG_Extrude.html)
- [计算体积](https://postgis.net/docs/manual-3.7/CG_Volume.html)

`postgis_sfcgal` 为 `postgis` 提供 SFCGAL 几何运算，包括拉伸、三维求交和体积计算。在数据库中启用前，先为该 PostgreSQL 实例安装支持 SFCGAL 的模块。

### 启用并查询库版本

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION postgis_sfcgal;
SELECT postgis_sfcgal_version();
```

### 拉伸底面并计算实体体积

示例将单位正方形沿竖直方向拉伸十个坐标单位。`CG_MakeSolid` 将闭合外壳标记为实体，供 `CG_Volume` 计算体积。三个坐标轴应使用共同的笛卡尔坐标系，并保持单位一致。

```sql
WITH footprint AS (
    SELECT ST_GeomFromText('POLYGON((0 0,1 0,1 1,0 1,0 0))') AS geom
)
SELECT CG_Volume(CG_MakeSolid(CG_Extrude(geom, 0, 0, 10))) AS volume
FROM footprint;
```

### 其他运算

`CG_3DIntersection`、`CG_3DDifference` 和 `CG_3DUnion` 分别用于三维求交、差集和并集。`CG_Tesselate` 将曲面剖分为三角形，`CG_StraightSkeleton` 计算多边形的直骨架。3.7 手册将以 `ST_` 开头的旧 SFCGAL 别名列为已弃用，新写的 SFCGAL 查询宜采用手册中的 `CG_` 名称。
