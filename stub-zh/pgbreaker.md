## 用法

来源：

- [README.md](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/README.md)
- [pgbreaker.control](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/pgbreaker.control)
- [pgbreaker--0.1.0.sql](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/sql/pgbreaker--0.1.0.sql)
- [reference.md](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/docs/reference.md)
- [LICENSE](https://api.pgxn.org/src/pgbreaker/pgbreaker-0.1.0/LICENSE)

`pgbreaker` 0.1.0 在 PostgreSQL 14–18 上按查询标识、数据库和角色匹配规则，限制并发或查询速率。规则保存在整个实例共享的内存中。先将库加入现有预加载列表并重启 PostgreSQL，再使用 SQL 接口。

### 先观测规则，再启用拦截

```ini
shared_preload_libraries = 'pgbreaker'
```

```sql
CREATE EXTENSION pgbreaker;
SELECT pgbreaker.set_rule(
  db_name => current_database(), role_name => 'app_reader',
  max_concurrency => 20, shadow => true
);
SELECT rule_id, active_count, shadows_total FROM pgbreaker.rules;
```

### 作用范围与运维

示例使用已有的应用角色。只有超级用户能修改规则。`pg_read_all_stats` 成员可以读取 `pgbreaker.rules` 和 `pgbreaker.status`。影子模式只统计本应拒绝的请求，开启拦截后返回 SQLSTATE `53P01`。当前有效角色为超级用户的操作，以及未进入执行器的管理语句，不受规则约束。

`pgbreaker.trip()` 阻止同一查询标识后续执行，`pgbreaker.remove_rule()` 移除规则。它不会取消已运行的查询。规则修改立即生效，不随调用事务回滚。规则持久化到当前节点的文件，修改后检查 `pgbreaker.status`。可重新加载 `pgbreaker.enabled` 关闭拦截，无需重启。
