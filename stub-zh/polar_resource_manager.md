## 用法

来源：

- [polar_resource_manager.control](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_resource_manager/polar_resource_manager.control)
- [polar_resource_manager.c](https://github.com/polardb/PolarDB-for-PostgreSQL/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/external/polar_resource_manager/polar_resource_manager.c)

`polar_resource_manager` 随 `polardb-17` 提供，用于在内存紧张时通过 PolarDB 后台进程回收会话内存。

### 使用方法

将 `polar_resource_manager` 加入 `shared_preload_libraries` 并重启。内存达到阈值时工作进程可以终止会话。在繁忙集群启用前需核对 `polar_resource_manager.enable_terminate_active`。

```sql
SHOW polar_resource_manager.enable_resource_manager;
```
