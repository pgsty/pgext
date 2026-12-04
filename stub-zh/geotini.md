## 用法

来源：


- [PostgreSQL documentation](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/README.md)
- [Source version](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/pgrx/Cargo.toml)
- [License](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/LICENSE)
- [Format transition](https://github.com/Duoquote/geotini/commit/db69b4269bec47617aa437b2b4d069fb367e57d2)
- [Control](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/pgrx/geotini.control)
- [SQL API definitions](https://github.com/Duoquote/geotini/blob/db69b4269bec47617aa437b2b4d069fb367e57d2/src/postgres/pgrx/src/lib.rs)

本文对应尚未发布的原生 0.1.0 源码修订。它使用 Rust/pgrx，声明支持 Linux/macOS 上的 PostgreSQL 15–19；上游测试平台为 Linux。控制文件将其标为可信扩展，因此管理员安装文件后，拥有数据库 CREATE 权限的角色即可启用。对象位于固定的 `geotini` 模式，无需预加载或重启。

```sql
CREATE EXTENSION geotini;
SELECT geotini.geotini_version();
WITH encoded AS (
  SELECT geotini.geotini_encode(
    '{"type":"Point","coordinates":[13.40495,52.52001]}'::jsonb, 5) AS value
)
SELECT value, geotini.geotini_decode(value) FROM encoded;
```

### 编码与解码

`geotini_encode` 接收 `jsonb` 或文本形式的 GeoJSON 几何对象，返回紧凑且适合 URL 的文本。`geotini_decode` 返回 GeoJSON，`geotini_try_decode` 对无效字符串返回 NULL，`geotini_encode_wkb` / `geotini_decode_wkb` 处理二进制几何输入输出。GeoJSON Feature 必须先提取其中的几何对象。

`precision` 默认为 5，允许保留 0–15 位小数；恰好位于中间的数向远离零的方向舍入。`z_precision` 与 `m_precision` 默认为 -1，表示继承主要精度。`checksum` 默认为 false。`favor` 接受 `default`、`size` 或 `speed`。将 `precision` 用作 SQL 命名参数时需要双引号。

```sql
SELECT geotini.geotini_encode(
  '{"type":"Point","coordinates":[13.40495,52.52001]}'::jsonb,
  "precision" => 6, checksum => true);
WITH encoded AS (
  SELECT geotini.geotini_encode_line(
    '{{38.5,-120.2},{40.7,-120.95}}'::float8[]) AS value
)
SELECT geotini.geotini_decode_line(value) FROM encoded;
```

`geotini_encode_line` 与 `geotini_decode_line` 使用二维数组，坐标顺序为纬度、经度，后面可带 Z 和 M 列；GeoJSON 的顺序则是经度、纬度。编码文本不携带 SRID；`geotini_decode_wkb` 的默认 SRID 为 0。函数具有不可变、严格和并行安全属性，可用于表达式索引与生成列。

### 边界与维护

支持与 GeoJSON 兼容的点、线、多边形、多几何对象和集合，要求坐标维度一致，集合嵌套不超过 32 层。曲线、曲面、TIN、三角形、XYM 几何、非有限坐标及不一致的维度会被拒绝。无效编码文本触发 SQLSTATE `22P02`，无效编码输入触发 `22023`。解码保留的是已存储的舍入后坐标，无法恢复编码时丢弃的精度。

本修订的格式变更提交明确说明，除已更新的 JavaScript 实现外，其余实现仍需移植以适应新测试向量。因此不应依赖较早 PostgreSQL README 中跨语言字节兼容的表述，也不宜将该预览格式用作稳定的归档格式。目前没有升级脚本。另一个纯 PL/pgSQL 实现使用相同模式及对象名，不能与原生扩展共存；其 PostgreSQL 12+ 兼容性声明不适用于本原生扩展。可选 PostGIS 包装函数由独立的 `geotini_postgis` 提供。
