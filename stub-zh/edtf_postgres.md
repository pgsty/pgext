## 用法

来源：

- [2.0.4 扩展用法](https://github.com/monumental-archive/edtf/blob/v2.0.4/crates/edtf-postgres/README.md)
- [2.0.4 控制文件](https://github.com/monumental-archive/edtf/blob/v2.0.4/crates/edtf-postgres/edtf_postgres.control)
- [上游 SQL 升级脚本](https://github.com/monumental-archive/edtf/tree/v2.0.4/crates/edtf-postgres/sql)
- [2.0.4 变更日志](https://github.com/monumental-archive/edtf/blob/v2.0.4/CHANGELOG.md)

`edtf_postgres` 2.0.4 按 ISO 8601-2:2019 Annex A 验证和规范化扩展日期时间表达式，计算日期边界并比较时间关系。

### 启用与查询

2.0.4 支持 PostgreSQL 15–19。扩展可信且可重定位，拥有数据库 `CREATE` 权限的角色即可安装，无需预加载。

```sql
CREATE EXTENSION edtf_postgres;
SELECT edtf_valid('1985-04-12');
SELECT edtf_level('1985-04-12/..');
SELECT edtf_canonical('1985-04-12');
SELECT edtf_min('1985-04'), edtf_max('1985-04');
SELECT edtf_relation('1985', '1986');
```

SQL 接口处理文本及派生日期，不引入存储型 EDTF 基础类型。限定符或不确定性重要时应保留原始输入，仅将派生边界用于相应查询语义。

### 2.0 版本边界

1.3.5 是最后支持 PostgreSQL 14 的版本。2.0.0 中，`edtf_min` 与 `edtf_max` 对超出 PostgreSQL 有限日期范围的边界返回负或正无穷，替代原先的 NULL；同时修正零年及更早年份的边界。采用新版本时应复核应用谓词与已经存储的派生值。

带 Y 前缀且达到 19 位或更多位数的年份会被拒绝。这个大版本也改变部分歧义范围的规范化与解释；替换已有规范化结果前，应使用代表性的历史输入重新验证。

### 升级到 2.0.4

2.0.1 和 2.0.2 标签的变更首次随 2.0.3 发布到注册表，其中包含对无空格日期范围的修正。2.0.4 更新了依赖。该标签附带的 SQL 脚本允许从 2.0.0 经 2.0.3 升到 2.0.4，也允许从 2.0.3 直接升级。已安装 2.0.1 或 2.0.2 的数据库没有可通往 2.0.4 的后续脚本。

安装新文件后，先查询服务器上实际可用的升级路径：

```sql
SELECT source, target, path
FROM pg_extension_update_paths('edtf_postgres')
WHERE target = '2.0.4' AND source IN ('2.0.0', '2.0.1', '2.0.2', '2.0.3')
ORDER BY source;
```

仅当当前版本存在有效路径时才执行 `ALTER EXTENSION edtf_postgres UPDATE TO '2.0.4'`。如果没有路径，先保留依赖对象并规划有支持的迁移方案。
