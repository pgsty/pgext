## 用法

来源：

- [polar_feature_utils.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_feature_utils/polar_feature_utils.control)
- [polar_feature_utils--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_feature_utils/polar_feature_utils--1.0.sql)

`polar_feature_utils` 随 `polardb-17` 提供，用于读取 PolarDB 内核的功能使用计数。

### 使用方法

该视图将内核维护的计数与功能名对应。PolarDB 会在初始化新集群时创建此扩展。

```sql
CREATE EXTENSION IF NOT EXISTS polar_feature_utils;
SELECT * FROM polar_feature_utils.polar_unique_feature_usage;
```
