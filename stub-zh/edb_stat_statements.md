## 用法

来源：

- [edb_stat_statements--1.0.sql](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/edb_stat_statements--1.0.sql)
- [edb_stat_statements.control](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/edb_stat_statements.control)
- [Makefile](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/Makefile)
- [edb_stat_statements.c](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/edb_stat_statements/edb_stat_statements.c)
- [LICENSE](https://github.com/geldata/gel/blob/9fddca7ed6740df98444fb57d16e9eb46bd66774/LICENSE)

跟踪 Gel（EdgeDB）查询的规划和执行统计。

### 启用与使用

```sql
CREATE EXTENSION edb_stat_statements;
SELECT * FROM edb_stat_statements_info;
```

使用为 Gel 的 PostgreSQL 后端构建的模块，将 `edb_stat_statements` 加入 `shared_preload_libraries` 后重启。由超级用户创建 SQL 对象。`edb_stat_statements` 展示已跟踪的语句和资源计数器。限制查询文本的访问权限，并保留重置函数的受限权限。
