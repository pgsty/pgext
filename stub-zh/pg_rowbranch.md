## 用法

来源：

- [README.md](https://github.com/JoongHyuk-Shin/pg_rowbranch/blob/dbf1af06eb3758a1f81b9f56e072611848c7420c/README.md)
- [pg_rowbranch.control](https://github.com/JoongHyuk-Shin/pg_rowbranch/blob/dbf1af06eb3758a1f81b9f56e072611848c7420c/pg_rowbranch.control)
- [pg_rowbranch--0.1.sql](https://github.com/JoongHyuk-Shin/pg_rowbranch/blob/dbf1af06eb3758a1f81b9f56e072611848c7420c/pg_rowbranch--0.1.sql)

`pg_rowbranch` 0.1.2 允许会话在具名分支中修改行，合并前可查看差异。在 PostgreSQL 18 上将 `pg_rowbranch` 追加到 `shared_preload_libraries` 并重启。以下示例供超级用户在新测试库中执行。

```sql
CREATE EXTENSION pg_rowbranch;
CREATE TABLE prices (id int PRIMARY KEY, amount int);
INSERT INTO prices VALUES (1, 20);
SELECT rowbranch.enable('prices');
SELECT rowbranch.create_branch('sale');
SET rowbranch.branch = 'sale';
UPDATE prices SET amount = 16 WHERE id = 1;
RESET rowbranch.branch;
SELECT * FROM rowbranch.diff('sale');
SELECT * FROM rowbranch.conflicts('sale');
```

此时 `main` 上的原值仍为 20。检查冲突后可用 `rowbranch.merge('sale')` 将变更合入父分支。将连接归还连接池前应重置分支。

调用 `rowbranch.enable` 时必须有主键，且只能存在 `main` 分支。启用后原表名指向内部存储上的视图。采用前需检查 DDL 和权限限制，临时表和分区表不适用。
