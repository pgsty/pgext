## Usage

Sources:

- [README](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/README.md)
- [Control](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/tzf.control)
- [Cargo](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/Cargo.toml)
- [Rust API](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/src/lib.rs)
- [Release](https://github.com/ringsaturn/pg-tzf/releases/tag/v0.4.0)

`tzf` 0.4.0 looks up timezone names from longitude and latitude. The source package is `pg_tzf`, while the SQL extension name is `tzf`. Current builds support PostgreSQL 15–19; PostgreSQL 14 belongs to earlier releases. Installation requires a superuser and needs no preload or restart.

### Create the extension

```sql
CREATE EXTENSION tzf;
```

The upstream project packages one build artifact per PostgreSQL major version.

### Functions

Coordinate lookup:

```sql
SELECT tzf_tzname(116.3883, 39.9289) AS timezone;
```

Batch coordinate lookup:

```sql
SELECT unnest(
  tzf_tzname_batch(
    ARRAY[-74.0060, -118.2437, 139.6917],
    ARRAY[40.7128, 34.0522, 35.6895]
  )
) AS timezones;
```

Point lookup:

```sql
SELECT tzf_tzname_point(point(-74.0060, 40.7128)) AS timezone;
```

Batch point lookup:

```sql
SELECT unnest(
  tzf_tzname_batch_points(
    ARRAY[
      point(-74.0060, 40.7128),
      point(-118.2437, 34.0522),
      point(139.6917, 35.6895)
    ]
  )
) AS timezones;
```


### Compatibility

Use longitude before latitude and keep paired arrays aligned. Version 0.4.0 adds PostgreSQL 19 support with pgrx 0.20.1; the four lookup APIs remain available. Select the artifact matching the server major version.
