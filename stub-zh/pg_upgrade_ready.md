## 用法

来源：

- [README.md](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/README.md)
- [pg_upgrade_ready.control](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/pg_upgrade_ready.control)
- [INSTALL.md](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/CHANGELOG.md)
- [pg_upgrade_ready--0.3.0.sql](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/pg_upgrade_ready--0.3.0.sql)

`pg_upgrade_ready` 检查当前数据库中可能阻碍大版本升级的目录项。在 PostgreSQL 14 或以上版本安装 SQL 文件，无需预加载或重启。以下示例由超级用户在准备升级到 18 的 PostgreSQL 17 上运行。

```sql
CREATE EXTENSION pg_upgrade_ready;
SELECT check_name, object, state
FROM upgrade_ready(18)
WHERE state IN ('blocking', 'review');
```

目标大版本须在 15 到 19 之间，且高于源端版本。逐库运行报告，并查看完整输出中标为 `not established` 的项目。扩展无法检查目标环境的动态库或区域设置，还需对实际集群运行 `pg_upgrade --check`。`upgrade_ready_command(18)` 只打印建议，需人工审核。
