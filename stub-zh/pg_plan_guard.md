## 用法

来源：

- [CHANGELOG 1.2.0](https://github.com/Manuelreyesbravo/pg_plan_guard/blob/v1.2.0/CHANGELOG.md)
- [pg_plan_guard--1.1.12--1.2.0.sql](https://github.com/Manuelreyesbravo/pg_plan_guard/blob/v1.2.0/pg_plan_guard--1.1.12--1.2.0.sql)
- [README.md](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/README.md)
- [pg_plan_guard.control](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/pg_plan_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/CHANGELOG.md)
- [pg_plan_guard--1.1.10--1.1.11.sql](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/pg_plan_guard--1.1.10--1.1.11.sql)
- [pg_plan_guard--1.1.11--1.1.12.sql](https://api.pgxn.org/src/pg_plan_guard/pg_plan_guard-1.1.12/pg_plan_guard--1.1.11--1.1.12.sql)

`pg_plan_guard` 1.1.12 保存认可的 PostgreSQL 19 计划 advice，在重新规划已有查询时检测变化。计划捕获会加载 PostgreSQL 19 的 contrib 库 `pg_plan_advice`。普通监控角色执行捕获时，需要先通过 `shared_preload_libraries` 预加载该库。

### 核心用法

```sql
LOAD 'pg_plan_advice';
CREATE EXTENSION pg_plan_guard;

SELECT plan_guard.capture(
    'semantic_search',
    'SELECT id FROM docs ORDER BY embedding <=> ''[1,2,3]'' LIMIT 10',
    'must use the vector index'
);

SELECT * FROM plan_guard.verify();
SELECT * FROM plan_guard.status WHERE state <> 'ok';
```

### 运行边界

`plan_guard.capture()` 保存查询、advice、作者和搜索路径。`plan_guard.verify()` 重新规划，`plan_guard.status` 提供状态；`plan_guard.drift_log` 记录状态转换并拒绝修改。规划在只读且回滚的子事务中以记录的作者身份执行，检查角色须有权切换到该身份。1.1.7 之前的基线没有作者记录，必须重新捕获，否则返回错误。安装会拒绝使用由无关普通角色预先创建的模式。规划可能调用函数，因此仍须只保存可信 SQL 并审查基线。`plan_guard.watch()` 可选使用 `pg_living_assertions` 0.5.6 或更高版本，普通捕获和验证不依赖它。`plan_guard.sync_stash()` 额外要求预加载 `pg_stash_advice`、重启并配置 stash。Apache-2.0 从 1.1.3 开始适用。

### 1.1.9 的角色隔离

1.1.9 在需要角色隔离时，通过作者拥有的临时 `SECURITY DEFINER` 函数规划已保存的 SQL。规划器求值的函数不能再通过重置角色或会话授权取回执行者身份。临时函数在只读规划子事务中创建并回滚。需要该执行环境时，作者须拥有数据库的 `TEMP` 权限，执行者须有权代理作者；权限不足会记录为基线错误。这修复了 1.1.7/1.1.8 中重置角色的逃逸路径，但保存的 SQL 仍须可信。

### 1.1.11 兼容性与依赖

1.1.11 在 PostgreSQL 18 及更早版本拒绝 `CREATE EXTENSION`，因为 `pg_plan_advice` 仅在 PostgreSQL 19 提供。PGXN META 元数据将 `pg_plan_advice` 视为必需依赖，将 `pg_living_assertions` 作为 `watch()` 的可选依赖。`sync_stash()` 在扩展安装模式中解析 `pg_stash_advice`；若该伴随扩展不存在，会把操作记录为失败。当前 SQL 版本为 1.1.12；替换文件后遵循提供的升级路径并重新连接。

### 1.1.10 的 Watch 权限

1.1.10 撤销 `PUBLIC` 对 `plan_guard.watch()` 的执行权限，应仅向允许登记监控任务的可信运维角色显式授权。1.1.9 的作者身份隔离、数据库 TEMP 权限及代理作者角色要求仍然有效。

### 当前兼容性

1.1.12 更新文档及已测试的兼容性，不改变 SQL 对象。上游记录的范围为 PostgreSQL 19.0。提供的 1.1.11 至 1.1.12 SQL 升级只推进扩展版本，上述角色权限与依赖要求继续适用。

### 升级到 1.2.0

上游 1.2.0 的 `capture()` 支持参数化语句，`verify()` 检查其通用计划。应用使用预备语句时，请用应用实际提交的参数化形式采集计划。

```sql
ALTER EXTENSION pg_plan_guard UPDATE TO '1.2.0';
```
