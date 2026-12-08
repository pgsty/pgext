## 用法

来源：

- [Release 0.1.1](https://github.com/Duoquote/geotini/releases/tag/postgres-v0.1.1)
- [README.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/CHANGELOG.md)
- [LICENSE](https://api.pgxn.org/src/geotini/geotini-0.1.1/LICENSE)
- [PGXN](https://pgxn.org/dist/geotini/0.1.1/)
- [Control](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/postgis/geotini_postgis.control)
- [SQL definitions](https://api.pgxn.org/src/geotini/geotini-0.1.1/plpgsql/geotini_postgis.sql)
- [SQL installer](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/postgis/install.sh)
- [Upgrade](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/postgis/geotini_postgis--0.1.0--0.1.1.sql)

`geotini_postgis` 0.1.1 在固定的 `geotini` 模式中添加 PostGIS 几何重载。它依赖 `geotini` 和 `postgis`，通过原生 Geotini 发行版支持 PostgreSQL 13–19。控制文件设置 `superuser=false`，安装角色仍须有权在该模式中创建函数。扩展不加载额外的库，无需预加载或重启。

### 转换几何数据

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

`geotini_encode` 接受 PostGIS `geometry`，经 WKB 编码坐标，保留受支持的 Z 和 M 值。`geotini_decode_geometry` 返回几何值，默认赋予 SRID 4326。二进制 `bytea` 使用 `geotini_encode_value` 和 `geotini_decode_geometry_value`。编码参数 `checksum` 接受 `none`、`short` 或 `full`。

编码会丢弃 SRID，解码只赋予 SRID，坐标不会发生变换。需要变换坐标时，应先调用 `ST_Transform`。SQL 安装脚本从已安装的扩展查找 PostGIS 模式。重载函数都是不可变、严格且并行安全的，可用于表达式索引。

### 限制和升级

编解码器支持与 GeoJSON 兼容的几何类型。曲线、曲面、TIN 和维度不一致的数据无效。使用 `max_length` 和 `max_positions` 限制解码。无效编码文本报 SQLSTATE `22P02`。

安装 0.1.1 扩展文件后，先升级 `geotini`，再执行 `ALTER EXTENSION geotini_postgis UPDATE`。升级保持 SQL API 和编码格式兼容。
