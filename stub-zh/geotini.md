## 用法

来源：

- [Release 0.1.1](https://github.com/Duoquote/geotini/releases/tag/postgres-v0.1.1)
- [README.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/geotini/geotini-0.1.1/CHANGELOG.md)
- [LICENSE](https://api.pgxn.org/src/geotini/geotini-0.1.1/LICENSE)
- [PGXN](https://pgxn.org/dist/geotini/0.1.1/)
- [Control](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/geotini.control)
- [Cargo.toml](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/Cargo.toml)
- [Upgrade](https://api.pgxn.org/src/geotini/geotini-0.1.1/pgrx/sql/geotini--0.1.0--0.1.1.sql)

`geotini` 0.1.1 将几何数据编码为紧凑的 URL 安全文本或二进制值。原生 Rust 扩展使用 pgrx 0.19.5，支持 PostgreSQL 13–19。扩展使用固定的 `geotini` 模式，标记为可信，无需预加载或重启。管理员安装扩展文件后，拥有数据库 `CREATE` 权限的角色可以启用它。

### 编码和解码

```sql
CREATE EXTENSION geotini;
SELECT geotini.geotini_version();
WITH encoded AS (
  SELECT geotini.geotini_encode(
    '{"type":"Point","coordinates":[13.40495,52.52001]}'::jsonb,
    "precision" => 6, checksum => 'full') AS value
)
SELECT value, geotini.geotini_decode(value, checksum => true) FROM encoded;
```

`geotini_encode` 接受 `jsonb` 或 `text` 形式的 GeoJSON 几何数据。使用 `geotini_try_decode` 可在文本无效时返回 NULL，使用 `geotini_encode_wkb` 和 `geotini_decode_wkb` 处理 WKB，使用 `_value` 系列函数处理紧凑的 `bytea`。GeoJSON 坐标按经度、纬度排列。`geotini_encode_line` 和 `geotini_decode_line` 的数组行按纬度、经度排列，可带 Z 和 M 值。

`precision` 默认保留 5 位小数，允许 0–15 位。`z_precision` 和 `m_precision` 默认均为 -1，表示沿用该精度。编码参数 `checksum` 接受 `none`、`short` 或 `full`。用 `favor => 'size'` 生成规范文本。解码器可以要求输入含校验值，并用 `max_length`、`max_positions` 限制字节数和坐标点数。

### 兼容性和升级

编码格式不携带 SRID。使用 `geotini_postgis` 获取 PostGIS 几何重载。无效编码文本报 SQLSTATE `22P02`，无效编码参数报 `22023`。解码返回按编码精度舍入的坐标。纯 PL/pgSQL 版本使用相同的模式和函数名，应单独安装在其他数据库。

从 0.1.0 升到 0.1.1 时，SQL API 和格式保持兼容。先安装与服务器 PostgreSQL 大版本匹配的 0.1.1 文件，再执行 `ALTER EXTENSION geotini UPDATE`。
