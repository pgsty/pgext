## 用法

来源：

- [README.md](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/README.md)
- [pg_config_risk.control](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/pg_config_risk.control)
- [INSTALL.md](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/CHANGELOG.md)
- [pg_config_risk--0.2.0.sql](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/pg_config_risk--0.2.0.sql)
- [pg_config_risk--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_config_risk/blob/f759aa462bb139392a973878b05c748b82bcd7f1/pg_config_risk--0.1.0--0.2.0.sql)

`pg_config_risk` 检查影响持久性和恢复能力的参数，并标明修正配置的生效方式。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份执行示例。扩展本身无需预加载或重启。

```sql
CREATE EXTENSION pg_config_risk;
SELECT * FROM config_risk_text();
```

固定检查清单读取 `pg_settings`，空结果只表示这些规则未命中。核对各项配置的来源，并查看 `config_risk_command()` 标注的重载或重启要求。函数不会修改配置。读取者需要报告函数及其辅助函数的 `EXECUTE` 权限。需要历史记录时，应单独调度 `config_risk_sample()` 并授予历史表写权限。

### 升级到 0.2.0

安装新文件后，从 0.1.0 升级时执行 `ALTER EXTENSION pg_config_risk UPDATE TO '0.2.0'`。升级修正函数查找路径，并按新返回类型重建 `config_risk()`。升级前保存依赖视图的定义，升级后重建视图并重新执行提示中的 `GRANT`。安装 `pg_limit_runway` 0.7.0 或以上版本后，还可估算事务 ID 回卷日期。
