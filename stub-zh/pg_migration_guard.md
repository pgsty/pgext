## 用法

来源：

- [README.md](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/README.md)
- [pg_migration_guard.control](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/pg_migration_guard.control)
- [INSTALL.md](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/CHANGELOG.md)
- [pg_migration_guard--0.2.0.sql](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/pg_migration_guard--0.2.0.sql)
- [pg_migration_guard--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/pg_migration_guard--0.1.0--0.2.0.sql)

`pg_migration_guard` 在迁移前评估 DDL 可能引发的锁冲突、表扫描和重写。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份执行示例。扩展本身无需预加载或重启。

```sql
CREATE EXTENSION pg_migration_guard;
CREATE TABLE migration_example (id bigint PRIMARY KEY);
SELECT * FROM migration_guard(
  'ALTER TABLE migration_example ADD COLUMN note text'
);
```

函数用已审查的语句形式匹配单条 DDL，不执行传入的语句。未识别的语句影响未知。`migration_guard_conflicts()` 显示当前冲突，实际部署时情况可能已变。调用者需要相关函数的 `EXECUTE` 权限和规则表的读取权限。可选的 `pg_lock_tree` 能补充根阻塞者。执行 `migration_guard_command()` 给出的步骤前应逐项审核。

### 升级到 0.2.0

安装新文件后，从 0.1.0 升级时执行 `ALTER EXTENSION pg_migration_guard UPDATE TO '0.2.0'`。单参数函数按调用者的搜索路径解析对象名。部署流水线可通过 `migration_guard(statement, search_path)` 明确指定路径。检查升级警告并执行其中列出的 `GRANT` 语句。原有读取角色需要两个重载的 `EXECUTE` 权限。
