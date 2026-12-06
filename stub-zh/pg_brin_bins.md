## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_brin_bins/pg_brin_bins-1.0.0/README.md)
- [pg_brin_bins.control](https://api.pgxn.org/src/pg_brin_bins/pg_brin_bins-1.0.0/pg_brin_bins.control)
- [pg_brin_bins--1.0.sql](https://api.pgxn.org/src/pg_brin_bins/pg_brin_bins-1.0.0/pg_brin_bins--1.0.sql)
- [pg_brin_bins.c](https://api.pgxn.org/src/pg_brin_bins/pg_brin_bins-1.0.0/pg_brin_bins.c)

`pg_brin_bins` 1.0 提供 BRIN 操作符类，用值域分箱位图概括每个数据块范围。上游面向 PostgreSQL 15 及以上版本，适用于大表中多个狭窄值域交错存储的情形。实际过滤效果取决于数据分布和边界选择。

### 创建分箱 BRIN 索引

这是可迁移模式的 C 扩展，由超级用户安装，无需预加载或重启服务器。下面创建示例表并显式选择值域：

```sql
CREATE EXTENSION pg_brin_bins;
CREATE TABLE measurements (temperature double precision);
CREATE INDEX measurements_temperature_bins ON measurements USING brin
  (temperature float8_bins_ops (min_boundary_value = -30, max_boundary_value = 200));
SELECT * FROM measurements WHERE temperature >= 10 AND temperature < 20;
```

必须同时指定 `min_boundary_value` 与 `max_boundary_value`，且前者小于后者。两者之间划分为 62 个等宽箱，另有两个箱分别存放低于下界及达到或超过上界的值。当一个块范围记录的箱均不与查询相交时，可跳过该范围。它仍是有损 BRIN 摘要，候选行需要重新检查。

### 类型与边界

可使用 `int2_bins_ops`、`int4_bins_ops`、`int8_bins_ops`、`float4_bins_ops`、`float8_bins_ops`、`date_bins_ops`、`timestamp_bins_ops` 或 `timestamptz_bins_ops`。支持 `<`、`<=`、`=`、`>=`、`>`，以及整数、浮点或日期时间操作符族内部的跨类型比较。

`brin_bins_datetime_value(date)` 返回自 2000-01-01 起的天数；timestamp 重载返回自该纪元起的微秒数，`timestamptz` 使用 UTC。日期时间边界应通过该函数换算，固定时间戳应显式写出时区。

### 维护

按实际分布选择边界，例如经过检查的分位数；离群值共用溢出箱。箱数固定为 64，内部箱始终等宽。应以代表性查询验证块跳过效果，并随数据增长维护 BRIN 摘要。本次源码只提供初始 1.0 安装脚本，没有升级脚本。

PGXN 分发版本为 1.0.0，control 与安装 SQL 保留扩展版本 1.0。
