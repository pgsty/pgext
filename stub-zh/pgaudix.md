## 用法

来源：

- [README.md](https://github.com/sipesistemas/pgaudix/blob/cd6e44480822c0963a730b6357c13525dc476bf5/README.md)
- [pgaudix.control](https://github.com/sipesistemas/pgaudix/blob/cd6e44480822c0963a730b6357c13525dc476bf5/pgaudix.control)
- [pgaudix--1.1.0--1.2.0.sql](https://github.com/sipesistemas/pgaudix/blob/cd6e44480822c0963a730b6357c13525dc476bf5/pgaudix--1.1.0--1.2.0.sql)
- [README.md](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/README.md)
- [pgaudix.control](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/pgaudix.control)
- [pgaudix--1.1.0.sql](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/pgaudix--1.1.0.sql)
- [pgaudix--1.0.0--1.1.0.sql](https://github.com/sipesistemas/pgaudix/blob/1c2d840c0485516ead1e900dd565a5f42ff3cc7d/pgaudix--1.0.0--1.1.0.sql)

`pgaudix` 1.1.0 将普通表的行镜像到审计表，并同步支持的 DDL 变更。此版本明确拒绝分区表、分区和使用继承的表。

### 核心工作流

```sql
CREATE EXTENSION pgaudix;
CREATE TABLE audit_example (id bigint PRIMARY KEY, amount numeric);
SELECT pgaudix.enable('audit_example'::regclass);
INSERT INTO audit_example VALUES (1, 10);
UPDATE audit_example SET amount = 20 WHERE id = 1;
SELECT audit_operation, id, amount FROM audit_example_audit ORDER BY audit_id;
SELECT * FROM pgaudix.status();
```

### 权限与身份

上游要求 PostgreSQL 16 及以上版本。安装需要超级用户，无需预加载。函数不向 `PUBLIC` 开放执行权限。对需要使用 `pgaudix.enable`、`pgaudix.disable` 与 `pgaudix.status` 的表所有者，应分别授予模式使用权和指定函数执行权；审计表读取权限另行授予。

`pgaudix.app_user` 与 `pgaudix.app_user_ip` 可在事务内记录应用提供的身份信息。这些值属于应用自行声明的信息，与已认证的数据库角色和客户端地址不同。

### 保留与升级

`pgaudix.disable(table)` 停止审计但保留历史；传入 `drop_data := true` 会删除审计表。删除源列或源表可能删除对应历史；如果需要保留，应先停用审计。更新操作记录新行，清空操作仅记录一次操作而不保留逐行删除内容。扩展不自动实施保留策略。

该版本提供 1.0.0 到 1.1.0 的 SQL 升级，但尚未验证从 0.2.0 直接升级的路径。不能假定 `ALTER EXTENSION` 会无损迁移，应先保全已有审计数据并明确规划迁移。恢复扩展依赖及镜像表结构时，需要服务器已具备扩展共享库。未发现明确的上游许可证。

### 1.1.0 的可选审计模式

`pgaudix.enable(target, audit_schema)` 可把新审计表放入已创建的独立模式，调用者需要该模式的 CREATE 权限。省略此选项时，审计表仍与源表位于同一模式。已有注册保留随源表移动的原行为，显式选择的审计模式则在源表移动时保持固定。应独立于源表权限设置审计读取权并保护审计存储。

### 1.2.0 的变化

发行构建面向 PostgreSQL 18 和 19。从 1.1.0 升级后，原有注册继续记录所有更新。使用 `pgaudix.set_ignore_columns` 可跳过只修改指定列的更新。按需单独授权新的重载函数。恢复 1.2.0 导出的数据时需使用该版本或更新版本。
