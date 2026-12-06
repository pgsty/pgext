## 用法

来源：

- [README.md](https://github.com/mmgghh/postgres-jdate/blob/f39e8383e2a0a28f61abc90945e761ebcff919e3/README.md)
- [jdate.control](https://github.com/mmgghh/postgres-jdate/blob/f39e8383e2a0a28f61abc90945e761ebcff919e3/jdate.control)
- [jdate--1.0.sql](https://github.com/mmgghh/postgres-jdate/blob/f39e8383e2a0a28f61abc90945e761ebcff919e3/jdate--1.0.sql)
- [SPECIFICATION.md](https://github.com/mmgghh/postgres-jdate/blob/f39e8383e2a0a28f61abc90945e761ebcff919e3/docs/SPECIFICATION.md)

`jdate` 提供波斯太阳历日期、时间戳与范围类型。发行版 1.0.1 使用 SQL 扩展版本 1.0。上游要求 PostgreSQL 16 或更高版本，并测试了 16–18。

### 启用与转换

安装服务端文件后，由超级用户创建扩展，无需预加载或重启。创建时确定安装模式：部分语法重载位于 `pg_catalog`，因此扩展不支持迁移模式。

```sql
CREATE EXTENSION jdate;
SELECT DATE '2024-03-20'::jdate;
SELECT '1403-01-01'::jdate::date;
SELECT jmonth_format(DATE '2024-04-20'::jdate);
```

结果依次为 `1403-01-01`、`2024-03-20` 和 `1403-02`。

### 日历操作

类型包括 `jdate`、`jtimestamp`、`jtimestamptz`、`jdaterange`、`jtsrange` 和 `jtstzrange`，其中标量类型支持 B-tree/hash 索引。`jdate_part`、`jdate_trunc`、`jday_format` 和 `jmonth_format` 提供日期字段及报表分组键；`jgenerate_series` 和 `jdate_bin` 用于生成时间序列或划分时间段。

```sql
SELECT '1403-06-31'::jdate + INTERVAL '1 month';
SELECT EXTRACT(month FROM '1403-05-15'::jdate);
SET timezone = 'Asia/Tehran';
SELECT '1403-01-01 12:00'::jtimestamp AT TIME ZONE 'Asia/Tehran';
```

月份运算会将不存在的月末日期收缩到有效日期。波斯历周截断以星期六为周首日。请显式转换无类型字面量和参数，以免产生重载歧义。文本输入按波斯历解释；转换公历值时，应从核心日期或时间戳类型进行类型转换。

### 边界与维护

有限日期范围受文档所述转换算法限制；超出范围的类型转换或日期运算会报错。`jtimestamptz` 的显示与本地日期转换取决于 `TimeZone`；以纪元秒数调用 `to_jdate` 使用 UTC 日期。索引表达式应明确报表时区。

补丁发行版保留 SQL 版本 1.0，因此升级至 1.0.1 无需 SQL 更新脚本。恢复备份前，目标服务器必须安装扩展文件，并由具有超级用户权限的角色完成扩展安装。
