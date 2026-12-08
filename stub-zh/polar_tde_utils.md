## 用法

来源：

- [polar_tde_utils.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_tde_utils/polar_tde_utils.control)
- [polar_tde_utils--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_tde_utils/polar_tde_utils--1.0.sql)

`polar_tde_utils` 随 `polardb-17` 提供，用于查看和校验 PolarDB 透明加密的密钥管理文件。

### 使用方法

在已配置透明加密的实例上运行查询，查看密钥管理元数据。管理函数 `polar_tde_update_kmgr_file` 会改写密钥管理文件。

```sql
CREATE EXTENSION IF NOT EXISTS polar_tde_utils;
SELECT kmgr_version_no FROM polar_tde_kmgr_info_view();
```
