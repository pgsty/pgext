## 用法

来源：

- [CHANGELOG 0.2.12](https://github.com/Manuelreyesbravo/pg_promise_guard/blob/v0.2.12/CHANGELOG.md)
- [pg_promise_guard--0.2.11--0.2.12.sql](https://github.com/Manuelreyesbravo/pg_promise_guard/blob/v0.2.12/pg_promise_guard--0.2.11--0.2.12.sql)
- [README.md](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/README.md)
- [pg_promise_guard.control](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/pg_promise_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/CHANGELOG.md)
- [pg_promise_guard--0.2.10--0.2.11.sql](https://api.pgxn.org/src/pg_promise_guard/pg_promise_guard-0.2.11/pg_promise_guard--0.2.10--0.2.11.sql)

`pg_promise_guard` 0.2.11 扫描系统目录，寻找已声明却不再完整执行的保证。它可为 `watch()` 使用 `pg_living_assertions` 0.5.6 或更高版本，以纯 SQL 实现，无需预加载。

### 核心用法

```sql
CREATE EXTENSION pg_promise_guard;

SELECT * FROM promise_guard.promise_breaks;
SELECT promise_guard.promises_kept();
SELECT promise_guard.promises_kept('app');
SELECT * FROM promise_guard.check_promises('app');
```

```sql
CREATE EXTENSION pg_living_assertions;
SELECT promise_guard.watch('public');
SELECT * FROM living_assertions.status;
```

### 0.2.10 依赖边界

0.2.10 将 `pg_living_assertions` 改为安装时可选依赖。普通系统目录检查无需它；在未安装时调用 `promise_guard.watch()` 会报告明确的依赖错误。监控角色仍可在文档授权下执行检查。已有安装会保留创建时记录的依赖。

### 运行边界

`promise_guard.check_promises()` 返回保证破坏与缺口，`promise_guard.promises_kept()` 仅在存在破坏时返回假，`promise_guard.watch()` 将结论写入持续断言。只接受 READ COMMITTED，不存在的模式会报错。被禁用的触发器、未执行的约束及失效的策略或规则可判为破坏；仅在复制模式触发的触发器、未验证的历史数据、已就绪但无效的唯一索引可判为缺口，仍允许重复值的失败索引则属于破坏。仅排除超级用户所属扩展的对象。0.2.7 之前的监测应退役后重建，以采用系统目录优先的名称解析。扫描不能证明物理完整性，也不审计全部权限。0.2.11 源码记录了 PostgreSQL 11–19 的测试。Apache-2.0 从 0.2.3 开始适用。

### 当前兼容性

0.2.11 更新文档及已测试的兼容性，不改变 SQL 对象。上游记录的范围为 PostgreSQL 11–19。提供的 0.2.10 至 0.2.11 SQL 升级只推进扩展版本，上述角色权限与依赖要求继续适用。

### 升级到 0.2.12

上游 0.2.12 修正了两类无效唯一索引的 `promises_kept()` 判定：分区表上尚未完整建立的索引，以及键已受其他有效唯一索引保护的索引。按结果类型筛选的程序还需识别 `disabled_constraint_trigger`。

```sql
ALTER EXTENSION pg_promise_guard UPDATE TO '0.2.12';
```
