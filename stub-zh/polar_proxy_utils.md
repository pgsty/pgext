## 用法

来源：

- [polar_proxy_utils.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_proxy_utils/polar_proxy_utils.control)
- [polar_proxy_utils--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_proxy_utils/polar_proxy_utils--1.0.sql)

`polar_proxy_utils` 随 `polardb-17` 提供，用于保存和查询 PolarDB 代理路由策略。

### 使用方法

该视图返回策略名、路由类型、读写模式及修改时间。通过 `polar_add_proxy_routing_strategy` 和 `polar_delete_proxy_routing_strategy` 管理底层记录。

```sql
CREATE EXTENSION IF NOT EXISTS polar_proxy_utils;
SELECT * FROM polar_proxy_all_routing_strategy;
```
