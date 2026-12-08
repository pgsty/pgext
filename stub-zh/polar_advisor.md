## 用法

来源：

- [polar_advisor.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_advisor/polar_advisor.control)
- [polar_advisor--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_advisor/polar_advisor--1.0.sql)

`polar_advisor` 随 `polardb-17` 提供，用于管理 PolarDB 维护窗口并筛选需要重建的索引。

### 使用方法

维护窗口的设置决定何时执行维护操作。1.1 提供 `polar_advisor.get_indexes_to_reindex`，用于筛选待重建的索引。

```sql
CREATE EXTENSION IF NOT EXISTS polar_advisor;
SELECT * FROM polar_advisor.get_advisor_window();
```
