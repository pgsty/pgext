## 用法

来源：

- [README.md](https://github.com/Snowflake-Labs/pg_ossie/blob/ace1c58726154c5c47e5b8dd7b9594d9f1fa6ef4/README.md)
- [pg_ossie.control](https://github.com/Snowflake-Labs/pg_ossie/blob/ace1c58726154c5c47e5b8dd7b9594d9f1fa6ef4/pg_ossie.control)
- [pg_ossie--0.1.0.sql](https://github.com/Snowflake-Labs/pg_ossie/blob/ace1c58726154c5c47e5b8dd7b9594d9f1fa6ef4/sql/pg_ossie--0.1.0.sql)
- [Makefile](https://github.com/Snowflake-Labs/pg_ossie/blob/ace1c58726154c5c47e5b8dd7b9594d9f1fa6ef4/Makefile)

`pg_ossie` 0.1.0 将每个 schema 的 Apache Ossie 语义模型文档保存为文本。此处核对的源码通过 SQL 和 PL/pgSQL 函数实现，要求 PostgreSQL 13 或更高版本。它不会生成业务语义，也不会校验 YAML。

### 启用与查看

安装扩展 SQL 文件后，由管理员启用固定且不可迁移的 `ossie` schema：

```sql
CREATE EXTENSION pg_ossie;
SELECT ossie.validation_info();
SELECT ossie.export_comments('public');
```

control 文件依赖 `plpgsql`；不需要共享库、预加载或重启服务器。`ossie.export_comments` 根据系统目录中的名称、注释、列、键和外键关系生成初始文档。将其作为模型使用前，应在外部审阅并校验。

### 保存与读取

在数据库之外保留已校验的 YAML 原件。在 psql 中可通过变量传入其内容：

```sql
SELECT ossie.set('public', :'validated_yaml', p_validated => true);
SELECT ossie.get('public');
SELECT * FROM ossie.list();
SELECT ossie.delete('public');
```

`ossie.set` 替换同名 schema 的文档，并更新时间戳和作者标签。不存在文档时，`ossie.get` 返回 NULL；`ossie.delete` 返回是否删除了记录。存储的规范版本默认为 0.1.1，与扩展版本相互独立。

### 权限与维护

函数以调用者权限执行。应用角色需要 `ossie.documents` 对应的 schema、函数和表权限；已核对的脚本没有提供通用的应用授权策略。`p_updated_by` 是调用者提供的元数据，并非经过独立认证的审计身份。

写入时未传入 `p_validated => true` 会收到外部校验提醒。`SET ossie.warn_on_set = off` 也能关闭提醒；这两种方式都不会执行校验。升级或删除扩展前，应保留独立文档副本，并核对备份是否覆盖扩展所属的表。删除扩展会移除其存储对象。
