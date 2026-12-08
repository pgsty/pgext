## 用法

来源：

- [KingresDB 0.3.1](https://github.com/KingresDB/Kingres/releases/tag/kingres-0.3.1-pg19)
- [Design and deployment](https://github.com/KingresDB/Kingres/blob/e10a803b8c65bd0e438a4979110c8e33ef13e709/kingres/docs/design/ldap-password-hook-0.3.1.md)
- [Library](https://github.com/KingresDB/Kingres/blob/e10a803b8c65bd0e438a4979110c8e33ef13e709/contrib/kingres_ldap_password/README.md)
- [PG18 module](https://github.com/KingresDB/Kingres/blob/fc5cd029e18536f789eec893f7b37a3fb190823a/contrib/kingres_ldap_password/README.md)
- [License](https://github.com/KingresDB/Kingres/blob/e10a803b8c65bd0e438a4979110c8e33ef13e709/LICENSE)

`kingres_ldap_password` 是 KingresDB 0.3.1 随 PostgreSQL 18 和 19 分支提供的预加载模块。它在登录时解析已保存的 LDAP 绑定密码，使受管的 `pg_hba.conf` 规则可以存储引用，避免把密码写入规则。这里的版本指 KingresDB 发行版。

### 启用模块

使用与服务器大版本匹配的 KingresDB 软件包和受管 LDAP 密钥存储。`kingresd` 配置 `kingres_ldap_password.store_dir`，并将 `kingres_ldap_password` 加入 `shared_preload_libraries`。模块在服务器启动时初始化。重启后检查受管配置，并用目标 LDAP 规则测试登录。

### 轮换和升级

使用 KingresDB 的密钥管理流程进行变更。切换认证规则前，确认所有服务器都具备已激活的密钥。0.3.1 更新了预加载列表，应按上游文档升级。LDAP 认证期间，绑定密码仍会进入登录后端的内存。应继续保护密钥存储，并采用适当的 LDAP 传输配置。
