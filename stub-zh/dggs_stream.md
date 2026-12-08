## 用法

来源：

- [Release](https://github.com/dmuldrew/dggs_stream/releases/tag/v0.8.0)
- [PostgreSQL guide](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/docs/engines/postgresql.md)
- [Control](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/crates/dggs-stream-pg/dggs_stream.control)
- [SQL](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/crates/dggs-stream-pg/sql/dggs_stream--0.8.0.sql)
- [License](https://github.com/dmuldrew/dggs_stream/blob/v0.8.0/LICENSE)

`dggs_stream` 0.8.0 将 GeoTIFF 像元聚合到 H3、A5、S2 或 HEALPix 网格单元。原生 Rust 库使用 PostgreSQL 函数管理器 ABI，支持小端 64 位系统上的 PostgreSQL 13–18。安装与服务器大版本匹配的文件后，以超级用户启用。无需预加载或重启。

### 聚合栅格

```sql
CREATE EXTENSION dggs_stream;

SELECT h3_hex, mean, count, min, max
FROM h3_raster_continuous_aggregate('/data/elevation.tif', 8);
```

文件由服务端读取。栅格函数向 `pg_read_server_files` 授权，并撤销了 `PUBLIC` 的执行权限。请使用数据库服务端可访问的输入，只向需要的角色授权。`h3_raster_continuous_aggregate` 返回单个分辨率下每个网格单元的统计值，`h3_raster_categorical_aggregate` 返回分类统计。各网格的函数还支持边界框、输入坐标系和无数据值选项。

### 迁移

`raster_h3` 是历史扩展名。0.8.0 发行版提供 `dggs_stream`，`ALTER EXTENSION` 无法跨扩展名升级。迁移前先盘点依赖对象和权限。恢复引用 `raster_h3` 的旧备份，仍需其原始控制文件、SQL 和库。
