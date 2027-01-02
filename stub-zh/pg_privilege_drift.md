## 用法

来源：

- [README.md](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/README.md)
- [pg_privilege_drift.control](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/pg_privilege_drift.control)
- [INSTALL.md](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/CHANGELOG.md)
- [pg_privilege_drift--0.2.0.sql](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/pg_privilege_drift--0.2.0.sql)

`pg_privilege_drift` 用于复核角色成员关系、授权和行安全策略。在 PostgreSQL 14–19 安装 SQL 文件，由超级用户在待审计的数据库启用扩展。无需预加载或重启。

```sql
CREATE EXTENSION pg_privilege_drift;
SELECT kind, count(*) AS findings
FROM privilege_drift()
GROUP BY kind
ORDER BY kind;
```

查看完整报告，与对象所有者逐项核实。仅对审计角色需要的函数授予 `EXECUTE` 权限。`privilege_drift_command()` 只打印建议，不会自动修改授权。变更前应核实应用依赖和继承权限。
