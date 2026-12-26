## 用法

来源：

- [docs/how-to/README.md](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/docs/how-to/README.md)
- [docs/examples/README.md](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/docs/examples/README.md)
- [docs/rules/README.md](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/docs/rules/README.md)
- [pglinter.control](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/pglinter.control)
- [Cargo.toml](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/Cargo.toml)
- [src/execute_rules.rs](https://github.com/pmpetit/pglinter/blob/af3a143af95f35c9e8a55aafc5f132af0cf91c07/src/execute_rules.rs)

`pglinter` 找出违反已启用规则的数据库对象。2.0.1 新增 PostgreSQL 19 支持，使用 `pgrx` 0.20.1 构建，覆盖 PostgreSQL 15–19。安装服务端文件后，对数据库有 `CREATE` 权限的角色可以启用这个可信扩展。

```sql
CREATE EXTENSION pglinter;
SELECT rule_code, message,
       (pg_identify_object(classid::oid, objid::oid, objsubid)).identity AS object_name
FROM pglinter.get_violations()
WHERE rule_code = 'B001';
```

`B001` 列出缺少主键的表。自 2.0.0 起，`pglinter.get_violations()` 取代了 `check()` 和 `check_rule()`。去掉筛选条件即可查看全部违规项。检查函数以 `SECURITY DEFINER` 方式运行，授权前应先核对权限。

### 检查和管理规则

```sql
SELECT pglinter.show_rules();
SELECT pglinter.explain_rule('B001');
SELECT pglinter.is_rule_enabled('B001');
SELECT pglinter.show_rule_queries('B001');
SELECT pglinter.list_rules();
```

规则变更应限于管理员。可调用 `pglinter.enable_rule('B001')` 或 `pglinter.disable_rule('B001')` 开关此项检查。用 `pglinter.export_rules_to_yaml()` 保存现有定义，审核变更后再通过 `pglinter.import_rules_from_yaml(yaml)` 导入。

### 批量操作与导出

`pglinter.enable_all_rules()` 和 `pglinter.disable_all_rules()` 会一次更改所有规则。管理员可以使用 `pglinter.export_rules_to_file()` 和 `pglinter.import_rules_from_file()` 在服务器上读写规则文件。消息模板由 `pglinter.export_rulemessages_to_yaml()` 和 `pglinter.import_rule_messages_from_yaml()` 单独管理。

### 规则家族

**基础规则（B 系列）：** B001 表缺少主键、B002 冗余索引、B003 外键缺少索引、B004 未使用的索引、B005 大写名称、B006 未使用的表、B007 跨模式外键、B008 外键类型不匹配、B009 共享触发器函数、B010 使用保留关键字、B011 单个模式存在多个所有者、B012 复合主键超过四列、B013 触发器逐行处理且没有 `WHERE` 子句。

**集群规则（C 系列）：** C002 不安全的 pg_hba.conf 条目、C003 使用 MD5 密码加密。

**模式规则（S 系列）：** S001 未设置默认角色授权、S002 名称带环境前缀或后缀、S003 public 模式未加固、S004 对象归系统角色所有、S005 单个模式存在多个所有者。
