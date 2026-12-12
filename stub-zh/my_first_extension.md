## 用法

来源：

- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/my_first_extension.control)
- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/my_first_extension--0.0.3.sql)
- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/my_first_extension.c)
- [Official source](https://github.com/DimonTheGood/PostgreSQL-Extension/blob/695aa0aed3b8a55ca1487c401071e5312bc5fb92/sql/my_first_extension-main-test.sql)

`my_first_extension` 0.0.3 是组合了数据表、PL/pgSQL 和 C 函数的 PostgreSQL 教学扩展。核验的源码包含完整安装脚本，以及使用 `CREATE EXTENSION` 的回归示例。它用于学习，不是通用生产功能。此修订未说明支持的 PostgreSQL 大版本范围，也未发布许可证授权。

### 演示扩展

安装匹配的原生库和 SQL 文件后，在可丢弃的学习数据库中以超级用户启用扩展。它没有声明预加载设置；按控制文件默认值，它不可迁移模式。

```sql
CREATE EXTENSION my_first_extension;
SELECT * FROM my_first_extension_table;
SELECT my_one();
SELECT my_two();
```

安装会创建 `my_first_extension_table`，包含序列主键和非空字符串，并写入一条问候记录。`my_one()` 是返回 1 的 PL/pgSQL 函数；`my_two()` 调用返回 2 的 C 函数。

### 范围与移除

SQL 还声明了 `warn_me(integer)` 与递归的 `my_factorial(integer)` C 示例。这些教学接口的输入与错误处理有限，不是经过验证的数值 API。未经源码审查，不应将其作为可信的应用功能对外提供。

删除扩展会移除其数据表和函数，包括后来写入该表的记录。源码提供 0.0.1 到 0.0.2、0.0.2 到 0.0.3 的升级脚本；学习这些升级过程时需保留匹配的原生共享库。扩展未声明后台工作进程、调度器或其他扩展依赖。
