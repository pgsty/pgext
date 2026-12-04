## 用法

来源：

- [README](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/README.md)
- [Control](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/tzf.control)
- [Cargo](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/Cargo.toml)
- [Rust API](https://github.com/ringsaturn/pg-tzf/blob/v0.4.0/src/lib.rs)
- [Release](https://github.com/ringsaturn/pg-tzf/releases/tag/v0.4.0)

`tzf` 0.4.0 根据经纬度查询时区名称。源码包名为 `pg_tzf`，SQL 扩展名为 `tzf`。当前版本支持 PostgreSQL 15–19，PostgreSQL 14 由较早发行版支持。安装需要超级用户，无需预加载或重启。

### 创建扩展

```sql
CREATE EXTENSION tzf;
```

上游项目按 PostgreSQL major version 提供一个构建产物。

### 函数

坐标查询：

```sql
SELECT tzf_tzname(116.3883, 39.9289) AS timezone;
```

批量坐标查询：

```sql
SELECT unnest(
  tzf_tzname_batch(
    ARRAY[-74.0060, -118.2437, 139.6917],
    ARRAY[40.7128, 34.0522, 35.6895]
  )
) AS timezones;
```

Point 查询：

```sql
SELECT tzf_tzname_point(point(-74.0060, 40.7128)) AS timezone;
```

批量 point 查询：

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


### 兼容性

坐标顺序为经度在前、纬度在后；批量数组须逐项对应。0.4.0 使用 pgrx 0.20.1 新增 PostgreSQL 19 支持，上述四个查询 API 保持可用。选择与服务器主版本匹配的制品。
