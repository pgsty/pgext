## 用法

来源：

- [README.md](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/README.md)
- [pg_dml_guard.control](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/pg_dml_guard.control)
- [pg_dml_guard--0.1.1.sql](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/sql/pg_dml_guard--0.1.1.sql)
- [pg_dml_guard--0.1.0--0.1.1.sql](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/sql/pg_dml_guard--0.1.0--0.1.1.sql)
- [LICENSE](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/LICENSE)

`pg_dml_guard` 0.1.1 在 PostgreSQL 12–19 上按角色限制每条语句可更新和删除的行数。超出额度时，语句返回 SQLSTATE `54000`，其更改随语句回滚。将库加入现有预加载列表并重启，再由超级用户在每个受保护的数据库中安装。

### 限制应用角色

```ini
shared_preload_libraries = 'pg_dml_guard'
```

```sql
CREATE EXTENSION pg_dml_guard;
SELECT dml_guard.set_limits('app_writer', 100, 10);
SELECT * FROM dml_guard.list_limits();
```

### 计数与维护

使用已有的角色。每次调用 `dml_guard.set_limits()` 都会替换两个额度。零表示不允许影响任何行，`NULL` 表示本规则不限制该操作。`dml_guard.effective_limits()` 查看实际限制，`dml_guard.remove_limits()` 移除规则。原有表权限仍然生效。同步触发器和级联产生的更新、删除共用外层语句的额度。

安装会为已有本地表添加触发器并获取 DDL 锁。规则按角色 OID 保存，超级用户可用 `dml_guard.export_rules()` 导出可迁移的规则。上游 0.1.1 测试覆盖 PostgreSQL 16.2 搭配 TimescaleDB 2.14.2。额度不限制普通插入，也无法回滚数据库外部的副作用。
