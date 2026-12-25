## 用法

来源：

- [README.md](https://github.com/brunolnetto/pg_eule/blob/66a73e875ae76e486a86ba785a3eb9406ac662fb/README.md)
- [pg_eule.control](https://github.com/brunolnetto/pg_eule/blob/66a73e875ae76e486a86ba785a3eb9406ac662fb/pg_eule.control)
- [Makefile](https://github.com/brunolnetto/pg_eule/blob/66a73e875ae76e486a86ba785a3eb9406ac662fb/Makefile)
- [pg_eule.sql](https://github.com/brunolnetto/pg_eule/blob/66a73e875ae76e486a86ba785a3eb9406ac662fb/pg_eule.sql)

`pg_eule` 0.3.0 根据元素实际所属的集合组合分组，可区分单一客群的成员与多个客群的重叠成员。它使用 SQL 和 PL/pgSQL，支持 PostgreSQL 14 及以上版本，无需预加载或超级用户。安装者需要创建模式和其中对象的权限。

```sql
CREATE EXTENSION pg_eule;
SELECT sets, elements
FROM eule.diagram('{"retail":[1,2],"online":[2,3]}'::jsonb)
WHERE cardinality(sets) > 1;
```

只有客户 2 同时属于两个客群。集合名含逗号时，请使用 `sets` 而非显示字段 `region_key`。重复查询时可用 `eule.load` 装载具名集合，再通过 `eule.regions` 读取。装载时只应传入可信 SQL。
