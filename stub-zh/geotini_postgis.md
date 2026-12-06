## 用法

来源：


- [PostgreSQL documentation](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/README.md)
- [Source version](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/pgrx/Cargo.toml)
- [License](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/LICENSE)
- [Format transition](https://github.com/Duoquote/geotini/commit/db69b4269bec47617aa437b2b4d069fb367e57d2)
- [Control](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/pgrx/postgis/geotini_postgis.control)
- [Versioned SQL installation](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/pgrx/postgis/install.sh)
- [SQL definitions](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/plpgsql/geotini_postgis.sql)

`geotini_postgis` 0.1.0 是原生 `geotini` 扩展尚未发布的 SQL 伴生扩展。控制文件要求 `geotini` 和 `postgis`，使用固定的 `geotini` 模式，并设置 superuser=false。安装两个前置扩展后，使用能够在该模式中创建函数的角色启用它。其兼容范围受原生扩展的 PostgreSQL 15–19 限制，不加载额外共享库，无需预加载或重启。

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

### 几何转换

`geotini_encode(geometry, ...)` 包装二进制几何编码，参数包括 `precision`（默认 5，范围 0–15）、`z_precision` 和 `m_precision`（默认 -1，表示继承）、`checksum`（false）以及 `favor`（`default`、`size` 或 `speed`）。`geotini_decode_geometry(text, srid)` 返回 PostGIS 几何对象，默认 SRID 为 4326。SQL 安装脚本将 PostGIS 的实际模式写入函数体，避免依赖调用者的搜索路径。

编码会丢弃 SRID，但不会转换坐标。需要转换坐标系时，应先显式调用 `ST_Transform`。解码仅赋予指定的 SRID，同样不执行坐标转换；使用 0 表示没有 SRID。编码会按选定精度舍入坐标。两个包装函数均具有不可变、严格和并行安全属性，可用于生成列或表达式索引。

### 边界与升级

几何类型支持范围以原生编码器可表示的 GeoJSON 类型为准，不支持曲线、曲面、TIN、三角形及 XYM 几何。无效字符串触发 SQLSTATE `22P02`，无效编码输入触发 `22023`。当前格式变更提交说明，JavaScript 以外的实现仍需移植，因此不能假定跨语言兼容或归档格式稳定。首个源码版本尚无升级脚本。纯 PL/pgSQL 替代实现采用另一种安装方式，但函数名称相同，不应覆盖安装到原生扩展族中。
