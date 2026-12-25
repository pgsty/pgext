## 用法

来源：

- [PostGIS 3.7.1 发布说明](https://postgis.net/2026/12/PostGIS-Patch-Releases/)
- [PostGIS 3.7 栅格函数](https://postgis.net/docs/manual-3.7/RT_reference.html)
- [PostGIS 3.7.1 控制文件](https://github.com/postgis/postgis/blob/3.7.1/extensions/postgis_raster/postgis_raster.control.in)
- [栅格导入与存储](https://postgis.net/docs/manual-3.7/using_raster_dataman.html)
- [上游栅格重分类修复](https://github.com/postgis/postgis/commit/ab5b0255a487b5859db3ce94636f46446158b379)
- [上游栅格字符串处理修复](https://github.com/postgis/postgis/commit/54ee375b4d06d713d9524e9493a30f36eeac091d)

`postgis_raster` 增加 `raster` 类型，用 SQL 处理栅格数据。它依赖 `postgis`，通过 GDAL 读写栅格文件。

### 导入 GeoTIFF

先以管理员身份连接目标数据库，启用两个扩展。下面的文件已经使用 EPSG:4326 坐标系。

```sql
CREATE EXTENSION postgis;
CREATE EXTENSION postgis_raster;
SELECT PostGIS_GDAL_Version();
```

```bash
raster2pgsql -s 4326 -t 100x100 -I -C -M elevation.tif public.dem | psql -X -v ON_ERROR_STOP=1 -d mydb
```

`raster2pgsql` 将 SQL 写到标准输出。此命令按 100×100 像素分块建表，创建空间索引和栅格约束，再分析表。SRID 参数为输入坐标设置标识。若源文件使用其他坐标系，应先重投影。

### 读取像元与统计量

```sql
SELECT rid, ST_Width(rast), ST_Height(rast), ST_NumBands(rast), ST_SRID(rast)
FROM public.dem ORDER BY rid LIMIT 5;

WITH sample AS (SELECT ST_SetSRID(ST_MakePoint(-73.985, 40.748), 4326) AS geom)
SELECT d.rid, ST_Value(d.rast, 1, s.geom) AS elevation
FROM public.dem AS d CROSS JOIN sample AS s
WHERE ST_Intersects(d.rast, s.geom);

SELECT rid, (ST_SummaryStats(rast, 1, true)).* FROM public.dem ORDER BY rid LIMIT 1;
```

采样点与栅格须使用同一 SRID。示例中的统计查询跳过 NoData 值，汇总一个分块。跨分块统计可用 `ST_SummaryStatsAgg`。`ST_Clip` 按几何边界裁剪栅格，`ST_MapAlgebra` 计算新的像元值，`ST_AsGDALRaster` 通过已启用的 GDAL 驱动导出。

### 维护

使用 3.7.0 系列时，应确认已安装的栅格库包含上游针对 CVE-2026-144604 和 CVE-2026-144605 的修复。发行版可以在 SQL 版本仍为 3.7.0 时回补这两项修复。安排升级时请核对供应方的软件包修订号或安全公告。
