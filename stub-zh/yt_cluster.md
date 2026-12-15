## 用法

来源：

- [ytpgc/README.md](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/ytpgc/README.md)
- [yt-core/README.md](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/yt-core/README.md)
- [ytpgc/yt_cluster.control.in](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/ytpgc/yt_cluster.control.in)
- [ytpgc/yt_cluster--1.21.sql](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/ytpgc/yt_cluster--1.21.sql)
- [ytpgc/Makefile](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/ytpgc/Makefile)
- [ytpgc/pg-versions.txt](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/ytpgc/pg-versions.txt)
- [ytpgc/src/yt_cluster.c](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/ytpgc/src/yt_cluster.c)
- [LICENSE](https://github.com/DBinvent/yt-cluster-lite/blob/a55733bbf75f4f64cd3719511ae58c4ca06d5df9/LICENSE)

`yt_cluster` 是 YT Cluster lite 中的 C 扩展。其 SQL/control 版本为 1.21，发行包补丁版本另行管理。它通过 Unix 套接字向配套 YT 节点发送选定表的行变更，并协调事务结束。上游提供 PostgreSQL 14–19 构建目标；实际同步还需要可用的节点与集群配置。

### 启用并选择表

安装匹配的共享库，并以超级用户权限创建扩展。为了让事务钩子在所有后端中生效，将库加入现有预加载设置并重启 PostgreSQL：

```ini
shared_preload_libraries = 'yt_cluster'
```

配置并授权配套节点后，可使用以下最小数据库流程：

```sql
CREATE EXTENSION yt_cluster;
SELECT yt_info();
CREATE TABLE public.sync_demo (id bigint PRIMARY KEY, value text);
SELECT yt_setup('public.sync_demo');
```

`yt_setup` 注册表并安装捕获行变更的触发器。表需要主键，参与节点上的表和配置也必须匹配。集群路由规则与本地注册分别控制同步范围；注册新表不会补传其已有行。

### 对象与事务行为

`yt_config` 保存配置。`yt_synchronize` 是行触发器；`yt_info`、`yt_merge` 和 `yt_complete` 分别提供节点信息、同步和事务结束接口。集群锁使用 `yt_advisory_lock`、`yt_try_advisory_lock`、`yt_advisory_unlock` 与 `yt_advisory_xact_lock`。`yt_create_sequence`、`yt_nextval` 和 `yt_cluster_sequences` 管理集群序列及列默认值。

`yt_cluster.auto_complete` 默认为 on，`yt_cluster.sync_delay_ms` 默认为零。`yt_cluster.delta` 默认为 off：仅当语句的变更能在冲突后按增量安全重算时才启用，不能盲目重试普通覆盖更新。`SET yt.node = 'local'` 可在当前会话中绕过集群行为。

客户端两阶段事务要求节点保留相应的集群事务。如果该事务已经丢失，请求的预备事务提交可能转为回滚；节点不可达时会拒绝结束事务。应用必须明确处理文档列出的事务错误。仅安装 SQL 扩展并不代表集群可用或认证已配置。

### 维护

该扩展不可迁移模式。恢复和故障切换环境需要可用的共享库与配套节点。现有安装应采用上游 `ytctl --batch` 升级流程，由其协调重启、SQL 更新及配置键迁移。单独执行 `ALTER EXTENSION yt_cluster UPDATE` 可能只发出警告，保留旧表结构或不兼容对象；恢复写入前应检查这些警告和同步状态。
