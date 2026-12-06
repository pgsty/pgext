## 用法

来源：

- [v0.0.4](https://github.com/yuuch/pg_yaap/releases/tag/v0.0.4)
- [configuration.md](https://github.com/yuuch/pg_yaap/blob/v0.0.4/docs/configuration.md)

- [README.md](https://github.com/yuuch/pg_yaap/blob/v0.0.3/README.md)
- [LICENSE](https://github.com/yuuch/pg_yaap/blob/v0.0.3/LICENSE)
- [pg_yaap.control](https://github.com/yuuch/pg_yaap/blob/v0.0.3/pg_yaap.control)
- [pg_yaap--1.0.sql](https://github.com/yuuch/pg_yaap/blob/v0.0.3/pg_yaap--1.0.sql)
- [docs/configuration.md](https://github.com/yuuch/pg_yaap/blob/v0.0.3/docs/configuration.md)
- [docs/pipeline_runtime.md](https://github.com/yuuch/pg_yaap/blob/v0.0.3/docs/pipeline_runtime.md)

`pg_yaap` 在 PostgreSQL 原生 Heap 存储上使用独立的分析优化器和 C++17 向量化执行器。发行版本 0.0.3 保留 control/SQL 版本 1.0，支持 PostgreSQL 18.x，已测试 18.3，仍属实验软件。

### 在会话中启用

安装匹配的库后，有权限的管理员可在当前会话加载。`CREATE EXTENSION pg_yaap` 在安装时也会执行 LOAD，但不会让后续会话自动安装钩子。可选的共享预加载作用于所有会话，并要求重启服务器。

```sql
LOAD 'pg_yaap';
SET pg_yaap.enabled = on;
SET pg_yaap.parallel_max_workers = 4;
EXPLAIN SELECT region, count(*) FROM sales GROUP BY region;
SELECT region, count(*) FROM sales GROUP BY region;
SET pg_yaap.enabled = off;
```

示例假定已存在持久化的 `sales` 表，工作进程无法访问 TEMP 缓冲区。普通 EXPLAIN 可查看 YAAP 是否接管，EXPLAIN ANALYZE 尚不支持。查询一旦被接管，执行错误会直接抛出，不会静默改用 PostgreSQL 执行器重试。

### 资源与限制

默认设置为 `pg_yaap.enabled=on`、`pg_yaap.parallel_max_workers=4` 和 `pg_yaap.memory_limit=256MB`。内存限制针对共享流水线阻断算子的有效载荷，不是进程全部 RSS 或 PostgreSQL 共享缓冲区上限；工作进程容量和落盘空间仍需单独规划。

不支持 DML 和特殊游标模式。数值执行使用不超过 128 位的定标值，不提供任意精度，也不支持 numeric NaN 或 Infinity。启用前应使用代表性查询检查类型、语义和结果。所安装构建可能要求匹配的 LLVM 组件，但无需转换表格式或使用独立存储引擎。

### 上游 0.0.3

0.0.3改进堆执行流程，并支持 NAMEOID 扫描和过滤。发布制品面向 Ubuntu24.04上的 PostgreSQL18，架构为 x86_64与aarch64。SQL版本仍为1.0；会话加载要求及上述实验性准入、错误边界仍然适用。

### 上游 0.0.4：可选 LLVM 提供器

0.0.4 将可选的 `yaap_llvmjit` 元组解构提供器与核心库分离。核心可不依赖 LLVM，通过 Generic 解构器运行。需要 LLVM 解构时，应安装与服务器匹配的提供器，再检查 `SHOW yaap.jit` 与 `SELECT yaap_jit_available()`。这不构成新的 SQL 扩展身份，也不改变表格式；`pg_yaap` 控制版本仍为 1.0。替换库后使用新会话；若采用共享预加载，则需重启。
