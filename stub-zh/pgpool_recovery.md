## 用法

来源：

- [SQL 控制文件](https://github.com/pgpool/pgpool2/blob/V4_8_0/src/sql/pgpool-recovery/pgpool_recovery.control)
- [1.4 版 SQL 函数](https://github.com/pgpool/pgpool2/blob/V4_8_0/src/sql/pgpool-recovery/pgpool_recovery--1.4.sql)
- [安装及恢复数据库](https://github.com/pgpool/pgpool2/blob/V4_8_0/doc/src/sgml/installation.sgml)
- [Pgpool-II 4.8.0 在线恢复](https://github.com/pgpool/pgpool2/blob/V4_8_0/doc/src/sgml/online-recovery.sgml)
- [恢复函数实现](https://github.com/pgpool/pgpool2/blob/V4_8_0/src/sql/pgpool-recovery/pgpool-recovery.c)

`pgpool_recovery` 提供 Pgpool-II 在线恢复时在后端调用的函数。Pgpool-II 4.8.0 随附的 SQL 扩展版本为 1.4。

### 安装到恢复数据库

在各后端主机安装扩展文件。以超级用户身份连接主库上由 Pgpool-II 的 `recovery_database` 指定的数据库（默认 `postgres`），执行以下语句。各个可能升为主库的后端都需要这些函数。

```sql
CREATE EXTENSION pgpool_recovery;
SELECT extversion FROM pg_extension WHERE extname = 'pgpool_recovery';
```

### 恢复后端节点

先将目标节点从连接池摘除并停止其 PostgreSQL 服务，再由管理员通过 `pcp_recovery_node` 发起恢复。Pgpool-II 以 PostgreSQL 超级用户 `recovery_user` 连接主库，通过 `pgpool_recovery` 执行主库数据目录中配置的第一阶段脚本。参数包含目标主机和数据目录。四参数 SQL 重载的第四个参数是 **主库** 端口。

流复制会跳过 `recovery_2nd_stage_command`，原生复制和快照隔离模式才执行第二阶段。随后 Pgpool-II 调用 `pgpool_remote_start` 启动恢复好的实例，检查连接后将节点接回连接池。脚本以 PostgreSQL 操作系统用户身份执行，应限制对脚本的写权限。

`pgpool_pgctl` 通过 `pgpool.pg_ctl` 控制本地实例，第二个参数是停机模式。检查节点是否可用时，可查询 Pgpool-II 节点状态或测试连接。
