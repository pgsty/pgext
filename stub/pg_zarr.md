## Usage

Sources:

- [README.md](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/README.md)
- [pg_zarr.control](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/pg_zarr.control)
- [Cargo.toml](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/Cargo.toml)
- [src/lib.rs](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/src/lib.rs)
- [docs/install.md](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/docs/install.md)
- [examples/demo.sql](https://github.com/HamzaMPSY/pg_zarr/blob/48e92bfb0ebc1dbdcc3d468e8f6537317fed9c2d/examples/demo.sql)

`pg_zarr` exposes one Zarr array per read-only foreign table on PostgreSQL 14–18. Install the Rust extension and enable it as a superuser. Replace the example path with the server-side path to the upstream `tests/fixtures/e2e.zarr` directory. The database service must be able to read it.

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

The reader supports Zarr v2 and a subset of v3. PostGIS is optional for spatial sampling. Restrict access to foreign servers and avoid broad scans of remote arrays. This early release has no SQL upgrade script. Replacing the library alone leaves existing SQL objects unchanged.
