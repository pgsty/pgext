## 用法

来源：

- [安装与适用范围](https://github.com/pgpool/pgpool2/blob/V4_7_4/doc/src/sgml/installation.sgml)
- [SQL 控制文件](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-regclass/pgpool_regclass.control)
- [1.0 版 SQL 函数](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-regclass/pgpool_regclass--1.0.sql)
- [名称解析实现](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-regclass/pgpool-regclass.c)
- [Pgpool-II 4.7.4 发布说明](https://github.com/pgpool/pgpool2/blob/V4_7_4/doc/src/sgml/release-4.7.sgml)

`pgpool_regclass` 为旧版 Pgpool-II 后端解析关系名。对于 PostgreSQL 8.0–9.3，如果不同模式中可能有同名关系，Pgpool-II 建议安装此函数。PostgreSQL 从 9.4 起内置 `to_regclass`。

### 当前 PostgreSQL 版本

```sql
SELECT pg_catalog.to_regclass('pg_catalog.pg_class');
```

内置函数查不到关系时返回 SQL NULL。Pgpool-II 4.7.4 修复了可选辅助模块在 PostgreSQL 19 上的编译问题，SQL 扩展版本仍为 1.0。

### 旧版辅助函数

在支持 `CREATE EXTENSION` 且需要此函数的后端上，由超级用户在经 Pgpool-II 访问的每个数据库中安装。在 `template1` 中安装后，以该模板新建的数据库也会包含此函数。

```sql
CREATE EXTENSION pgpool_regclass;
SELECT pg_catalog.pgpool_regclass('pg_catalog.pg_class');
```

函数接受 `cstring` 类型的关系名，返回 `oid`。关系或模式不存在时返回无效 OID（零）。使用带模式名的关系名可以避免搜索路径影响解析结果。
