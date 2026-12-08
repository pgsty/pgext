## 用法

来源：

- [polar_smgrperf.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_smgrperf/polar_smgrperf.control)
- [polar_smgrperf--1.0.sql](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_smgrperf/polar_smgrperf--1.0.sql)

`polar_smgrperf` 随 `polardb-17` 提供，用于对 PolarDB 存储管理器的块操作进行基准测试。

### 使用方法

查询返回基准测试文件的路径。在测试实例中，`polar_smgrperf_prepare` 创建测试文件，`polar_smgrperf_read` 测试块访问，`polar_smgrperf_cleanup` 清理文件。

```sql
CREATE EXTENSION IF NOT EXISTS polar_smgrperf;
SELECT polar_smgrperf_filepath();
```
