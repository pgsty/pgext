## 用法

来源：


- [README.md](https://github.com/spa5k/pg_strict/blob/v1.1.0/README.md)
- [pg_strict.control](https://github.com/spa5k/pg_strict/blob/v1.1.0/pg_strict.control)
- [Cargo.toml](https://github.com/spa5k/pg_strict/blob/v1.1.0/Cargo.toml)
- [src/api.rs](https://github.com/spa5k/pg_strict/blob/v1.1.0/src/api.rs)
- [src/lib.rs](https://github.com/spa5k/pg_strict/blob/v1.1.0/src/lib.rs)
- [src/guc.rs](https://github.com/spa5k/pg_strict/blob/v1.1.0/src/guc.rs)

`pg_strict` 1.1.0 对缺少 WHERE 子句的顶层 UPDATE 与 DELETE 语句告警或阻止执行。当前构建支持 PostgreSQL 15–19；PostgreSQL 13、14 用户需使用旧的 1.0.5 发布。

### 启用钩子

将库加入现有预加载列表，重启 PostgreSQL，再以所需管理员权限创建扩展：

```ini
shared_preload_libraries = 'pg_strict'
```

```sql
CREATE EXTENSION pg_strict;
SET pg_strict.require_where_on_update = 'on';
SET pg_strict.require_where_on_delete = 'warn';
```

两个设置均接受 `off`、`warn`、`on`，默认均为 `off`。`SET LOCAL` 将设置限定在当前事务内。启用钩子时须保留其他已有预加载库。

### 检查与验证

```sql
SELECT pg_strict_version();
SELECT * FROM pg_strict_config();
SELECT pg_strict_check_where_clause('DELETE FROM t', 'DELETE');
SELECT pg_strict_validate_update('UPDATE t SET x = 1 WHERE id = 42');
SELECT pg_strict_validate_delete('DELETE FROM t WHERE id = 42');
SELECT pg_strict_enable_update();
SELECT pg_strict_warn_delete();
SELECT pg_strict_disable_delete();
```

`pg_strict_set_update_mode(mode)` 与 `pg_strict_set_delete_mode(mode)` 设置对应模式。辅助函数检查语句形态，不会安全地模拟修改，也不能证明受影响行数。

### 限制与升级

检查以子句是否存在为依据：任何非空 WHERE 子句均可满足要求，包括匹配所有行的条件。它不是授权边界，也不是针对所有嵌套语句形态的通用保护。1.1.0 更新了 PostgreSQL 19 钩子兼容性；应安装匹配大版本的库，重启预加载进程并使用配套 SQL 文件，先验证代表性应用语句再依赖其行为。
