## 用法

来源：

- [gms_assert.control](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_assert/gms_assert.control)
- [gms_assert--1.0.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_assert/gms_assert--1.0.sql)
- [gms_assert.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/server/gms_assert.html)
- [License](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/License)

`gms_assert` 1.0 为 openGauss 提供输入引用和 SQL 名称验证。它是随 openGauss 提供的内核兼容扩展，不是可直接安装到上游 PostgreSQL 的通用扩展。

### 使用

由管理员启用已安装的扩展：

```sql
CREATE EXTENSION gms_assert;
SELECT gms_assert.enquote_literal('hello');
SELECT gms_assert.enquote_name('mixed_case', false);
SELECT gms_assert.simple_sql_name('table_name');
SELECT gms_assert.schema_name('public');
```

`gms_assert.noop` 不做验证，直接返回输入。`gms_assert.enquote_literal` 引用字面值并检查内部引号配对；`gms_assert.enquote_name` 引用标识符，并可转换为大写。`gms_assert.simple_sql_name`、`gms_assert.qualified_sql_name` 检查文档规定的名称语法。`gms_assert.schema_name`、`gms_assert.sql_object_name` 在调用者访问权限范围内检查已存在对象。

### 边界

这些函数只验证特定属性，不验证完整 SQL 语句或授权策略。非法输入会报错；不能将无操作函数当作验证器。普通值仍应使用参数绑定。扩展创建固定的 `gms_assert` schema，并向 PUBLIC 授予 schema 使用权，应检查应用角色的函数权限。使用 CASCADE 删除扩展会同时删除依赖对象。
