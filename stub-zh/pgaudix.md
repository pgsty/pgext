## 用法

来源：

- [1.2.2 用法与升级说明](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/README.md)
- [扩展控制文件](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix.control)
- [1.2.2 SQL 接口](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix--1.2.2.sql)
- [从 1.2.0 升至 1.2.1](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix--1.2.0--1.2.1.sql)
- [从 1.2.1 升至 1.2.2](https://github.com/sipesistemas/pgaudix/blob/v1.2.2/pgaudix--1.2.1--1.2.2.sql)

`pgaudix` 1.2.2 将普通表的行镜像到审计表，并同步支持的 DDL 变更。此版本明确拒绝分区表、分区和使用继承的表。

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

1.2.2 版上游文档要求 PostgreSQL 18 及以上版本。安装需要超级用户，无需预加载。函数不向 `PUBLIC` 开放执行权限。对需要使用 `pgaudix.enable`、`pgaudix.disable` 与 `pgaudix.status` 的表所有者，应分别授予模式使用权和指定函数执行权；审计表读取权限另行授予。

`pgaudix.app_user` 与 `pgaudix.app_user_ip` 可在事务内记录应用提供的身份信息。这些值属于应用自行声明的信息，与已认证的数据库角色和客户端地址不同。

### 保留与升级

`pgaudix.disable(table)` 停止审计但保留历史；传入 `drop_data := true` 会删除审计表。删除源列或源表可能删除对应历史；如果需要保留，应先停用审计。更新操作记录新行，清空操作仅记录一次操作而不保留逐行删除内容。扩展不自动实施保留策略。

恢复备份时，先安装扩展库，并一并恢复审计登记表和镜像表。

### 1.1.0 的可选审计模式

`pgaudix.enable(target, audit_schema)` 可把新审计表放入已创建的独立模式，调用者需要该模式的 CREATE 权限。省略此选项时，审计表仍与源表位于同一模式。已有注册保留随源表移动的原行为，显式选择的审计模式则在源表移动时保持固定。应独立于源表权限设置审计读取权并保护审计存储。

### 1.2.0 的变化

发行构建面向 PostgreSQL 18 和 19。从 1.1.0 升级后，原有注册继续记录所有更新。使用 `pgaudix.set_ignore_columns` 可跳过只修改指定列的更新。按需单独授权新的重载函数。恢复 1.2.0 导出的数据时需使用该版本或更新版本。

### 从 1.2.0 升级到 1.2.2

执行升级前先备份审计历史。1.2.1 这一步会清理因级联 DDL 已失去对应源列的审计列，其中的历史数据也会删除。1.2.2 修正了审计表需要重建时给出的操作提示：建议的 `pgaudix.enable` 调用会保留已配置的审计模式和忽略列。需要保留历史时，应保留原审计表。该补丁沿用原有 API 和登记表结构。

```sql
ALTER EXTENSION pgaudix UPDATE TO '1.2.2';
```
