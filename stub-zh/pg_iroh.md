## 用法

来源：

- [README.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/README.md)
- [pg_iroh.control](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/pg_iroh.control)
- [sql/pg_iroh--0.1.3.sql](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/sql/pg_iroh--0.1.3.sql)
- [docs/configuration.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/configuration.md)
- [docs/authentication-operations.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/authentication-operations.md)
- [docs/relay-metrics.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/relay-metrics.md)
- [docs/releases.md](https://github.com/dlotterman/pg-iroh/blob/25066fec932db4a6c54d011f5612fbcbda2ba89b2e9d86bdc695b7e366eb671f/docs/releases.md)

`pg_iroh` 0.1.3 通过 Rust 辅助进程在 Iroh 上承载 PostgreSQL 连接。这是尚未正式发布的实验性源码版本。主要部署说明面向 Linux/glibc 上的 PostgreSQL18；PG16/17 制品冒烟检查不代表生产环境认证。

### 启用传输

准备由 PostgreSQL 操作系统用户持有且权限受限的服务端密钥与对端策略文件。空策略文件不会接纳任何对端。将库追加到现有预加载列表，配置匹配的辅助程序，然后重启 PostgreSQL：

```ini
shared_preload_libraries = 'pg_iroh'
pg_iroh.enabled = on
pg_iroh.helper_path = '/usr/lib/postgresql/18/bin/pg-iroh'
pg_iroh.key_file = '/var/lib/pg-iroh/server.key'
pg_iroh.peer_policy_file = '/var/lib/pg-iroh/peers'
pg_iroh.relay_urls = 'default'
```

可选的 SQL 扩展只安装诊断函数，不负责启用传输。数据库超级用户可安装并检查：

```sql
CREATE EXTENSION pg_iroh;
SELECT pg_iroh_version(), pg_iroh_ready();
SELECT generation, observed_at, available, stale,
       connections_accepted, bytes_to_backend, bytes_to_peer
FROM pg_iroh_stats();
```

### 认证与运维

`pg_iroh_ready()` 表示启动就绪，不持续证明数据库或中继健康。`pg_iroh_stats()` 提供可用性、新鲜度、流量和拒绝计数；超过三秒的样本会标为过期。就绪与统计函数已撤销 PUBLIC 的执行权限，应只向合适的监控角色授权。

Iroh 对端准入与 PostgreSQL 认证相互独立。需要配置 PostgreSQL TLS、数据库凭据和匹配的 pg_hba.conf 规则；文档中的辅助进程源地址为 127.0.0.2。获准接入的对端仍需合法数据库登录。使用本地转发客户端时也应保留证书校验。

所有 `pg_iroh.*` 设置均为管理员级启动参数，修改后需要重启。辅助进程以数据库操作系统账户的权限运行，不提供沙箱隔离。升级时应同时替换模块与辅助程序，并保护、备份身份和策略文件。连接中断应由应用显式处理，SQL 不会自动重试。
