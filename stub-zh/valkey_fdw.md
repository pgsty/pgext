## 用法

来源：

- [Official source](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/README.md)
- [Official source](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/valkey_fdw.control)
- [Official source](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/valkey_fdw--1.0.sql)
- [valkey_fdw.c](https://github.com/hyperspike/valkey_fdw/blob/v1.0.0/valkey_fdw.c)
- [Official source](https://github.com/hyperspike/valkey_fdw/releases/tag/v1.0.0)

`valkey_fdw` 通过外部表读取和修改 Valkey 服务器的数据。发行版 1.0.0 保留 SQL 版本 `1.0`，同一源码支持 PostgreSQL 17–19，依赖启用 TLS 的 libvalkey 0.3 或更新版本以及 OpenSSL。安装需要超级用户，不要求预加载。

### 连接与查询

```sql
CREATE EXTENSION valkey_fdw;
CREATE SERVER valkey_server FOREIGN DATA WRAPPER valkey_fdw
    OPTIONS (address '127.0.0.1', port '6379');
CREATE USER MAPPING FOR CURRENT_USER SERVER valkey_server;
CREATE FOREIGN TABLE valkey_kv (key text, val text)
    SERVER valkey_server OPTIONS (database '0');
SELECT * FROM valkey_kv WHERE key = 'session:42';
```

示例假设本地 Valkey 允许免密连接。即使无需密码，查询角色也必须有用户映射。用户映射接受 `password` 和可选的 ACL `username`，后者必须配合密码使用。仅向指定角色授予服务器访问权限并创建映射。表选项包括 `tabletype`、`tablekeyprefix`、`tablekeyset` 和 `singleton_key`。两个键过滤选项互斥，也都不能与 `singleton_key` 组合。

### 集群与 TLS

服务器选项 `cluster 'true'` 启用集群路由，`address` 可以列出种子节点。每个主节点公布的地址都必须可达。集群中使用非零数据库需要 Valkey 9，并启用 `cluster-databases`。

通过 `tls 'true'` 启用 TLS。`tls_verify` 默认是 `full`，同时核验 CA 与主机名。证书和密钥文件选项仅允许超级用户设置，路径需能由 PostgreSQL 服务账户读取。应核对每个节点公布的名称与证书是否匹配，或设置这些证书共有的适当 `tls_server_name`。

### 一致性与升级

扫描不是 MVCC 快照，可能返回重复键。只会下推一个针对 `key` 的等值条件。集群节点故障会使查询失败。跨哈希槽重命名键采用先复制再删除的方式，中断后可能保留两个键。因此，外部写入不能为远端数据提供 PostgreSQL 事务语义。

替换正式发布前的主分支构建之前，应检查服务器定义：以前被忽略的 `address`、`port`、`password` 和 `database` 现在会生效。读取权限错误现在会使查询失败，不再静默遗漏记录。恢复备份前需修正单键选项与过滤选项的冲突。本次 SQL 没有变化：安装新共享库并重新连接即可，不需要执行 `ALTER EXTENSION`。
