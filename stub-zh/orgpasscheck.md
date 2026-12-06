## 用法

来源：

- [README.md](https://api.pgxn.org/src/orgpasscheck/orgpasscheck-5.0.0/README.md)
- [orgpasscheck.control](https://api.pgxn.org/src/orgpasscheck/orgpasscheck-5.0.0/orgpasscheck.control)
- [orgpasscheck--5.0.sql](https://api.pgxn.org/src/orgpasscheck/orgpasscheck-5.0.0/orgpasscheck--5.0.sql)
- [orgpasscheck.c](https://api.pgxn.org/src/orgpasscheck/orgpasscheck-5.0.0/orgpasscheck.c)
- [META.json](https://api.pgxn.org/src/orgpasscheck/orgpasscheck-5.0.0/META.json)
- [LICENSE](https://api.pgxn.org/src/orgpasscheck/orgpasscheck-5.0.0/LICENSE)

`orgpasscheck` 通过 `check_password_hook` 执行密码复杂度、词典与黑名单、历史复用以及最小使用期限检查。所审阅 PGXN 发行版为 5.0.0，实际 SQL/control 版本仍为 5.0。要求 PostgreSQL 16 或更高版本，不依赖 `pgcrypto` 或 `pg_trgm`。

### 启用钩子与 SQL 对象

安装匹配的库后，将其加入现有预加载列表并重启 PostgreSQL。由超级用户在用于密码管理的数据库中创建固定模式和扩展。

```ini
shared_preload_libraries = 'orgpasscheck'
```

```sql
CREATE SCHEMA orgpasscheck;
CREATE EXTENSION orgpasscheck;
SELECT * FROM orgpasscheck.version_info;
SELECT * FROM orgpasscheck.policy_summary;
```

钩子在整个集群中预加载，而策略和历史表属于各自数据库。修改密码的会话必须连接到包含这些对象的数据库；C 代码直接访问这些表，不会在缺表时静默跳过。该扩展不可重定位。

### 密码管理

创建账户使用 `orgpasscheck.create_user(p_username, p_password, p_login, p_superuser, p_expiry_days)`，轮换密码使用 `orgpasscheck.change_password(p_username, p_password, p_expiry_days)`。应由可信应用通过绑定参数传递机密，并检查语句、参数日志和客户端历史；明文密码必须送达服务器，日志或历史配置不当时可能泄露。

预先散列的密码输入会被拒绝。包括 psql `\password` 在内、发送前先散列密码的客户端工具，无法通过调整 `password_encryption` 满足此策略。`VALID UNTIL` 有效期由 SQL 包装函数设置，而非 C 钩子执行；直接操作角色的 DDL 可以绕过这套有效期流程。

管理角色为 `orgpasscheck_admin`；`pg_monitor` 获得扩展表和视图的读取权限。SQL 辅助函数采用 `SECURITY DEFINER`，且源码在内部授权检查中使用 `current_setting('is_superuser')`。不能将文档声称的自助操作边界视为已经独立验证：向普通用户开放包装函数前，应限制模式与函数权限到可信管理员，并审查实际权限。

### 策略与维护

超级用户可在运行时修改 `orgpasscheck.*` 参数。默认策略包括长度 12–256、大写字母、小写字母、数字和特殊字符各至少一个、保留五条历史、最短使用一天以及 45 天有效期。`orgpasscheck.max_length` 限制扫描工作量。词典和黑名单使用子串匹配；大小写混合、连续字符与用户名相似度检查均可配置。

```sql
SELECT orgpasscheck.add_blacklist('acmecorp', 'Company name');
SELECT * FROM orgpasscheck.user_password_status;
SELECT * FROM orgpasscheck.expired_passwords;
SELECT * FROM orgpasscheck.rotation_report;
```

有效期豁免通过 `orgpasscheck` 模式中的 `add_expiry_exemption`、`remove_expiry_exemption` 和 `list_expiry_exemptions` 管理；清理函数用于维护历史与审计保留期限。历史保存带盐 SHA-256 值，包装函数的审计记录保存操作而不保存密码。表和备份仍包含安全敏感元数据，应加以保护。

`policy_summary` 向 PUBLIC 授予了 SELECT 权限；不希望公开策略时应收紧权限。替换库后需要重启。此发行包仅包含 5.0 安装 SQL，因此软件包版本变为 5.0.0 并不意味着存在 `ALTER EXTENSION ... UPDATE TO '5.0.0'` 升级路径。
