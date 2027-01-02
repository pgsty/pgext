## 用法

来源：

- [README.md](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/README.md)
- [pg_zarr.control](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/pg_zarr.control)
- [Cargo.toml](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/Cargo.toml)
- [src/lib.rs](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/src/lib.rs)
- [docs/install.md](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/docs/install.md)
- [examples/demo.sql](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/examples/demo.sql)

`pg_zarr` 在 PostgreSQL 14–18 上将每个 Zarr 数组映射为一张只读外部表。安装 Rust 扩展后，由超级用户启用。将示例路径替换为服务器上游源码中的 `tests/fixtures/e2e.zarr` 目录，确保数据库服务进程有权读取。

```sql
CREATE EXTENSION pg_zarr;
CREATE SERVER demo_v2 FOREIGN DATA WRAPPER zarr_fdw
  OPTIONS (store_url 'file:///srv/pg_zarr/tests/fixtures/e2e.zarr');
SELECT path, shape, dtype FROM zarr_inspect('demo_v2');
CREATE FOREIGN TABLE demo_temperature (
    time timestamptz, y double precision, x double precision, value real
) SERVER demo_v2 OPTIONS (array_group 'nested/raw', time_from_attrs 'true');
SELECT count(*), sum(value) FROM demo_temperature;
```

读取器支持 Zarr v2 及部分 v3 格式。空间采样可选用 PostGIS。应限制外部服务器的访问权限，避免大范围扫描远程数组。当前早期版本没有 SQL 升级脚本，仅替换库文件不会更新已有的 SQL 对象。
