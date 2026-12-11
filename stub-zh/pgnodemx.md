## 用法

来源：

- [2.0.1 用法与配置](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/README.md)
- [SQL 控制文件](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/pgnodemx.control)
- [SQL 函数与权限](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/pgnodemx--2.0.sql)
- [启动参数实现](https://github.com/pgnodemx/pgnodemx/blob/v2.0.1/pgnodemx.c)

`pgnodemx` 让 PostgreSQL 10 及以上版本通过 SQL 读取操作系统指标。2.0.1 软件包安装的 SQL 扩展版本为 2.0。Linux 指标的范围取决于 PostgreSQL 服务进程能看到的文件和命名空间。

### 启用并读取指标

在已有的 `shared_preload_libraries` 列表中加入 `pgnodemx`，重启 PostgreSQL，再由超级用户在需要查询指标的数据库中创建扩展。仅将允许读取主机指标的监控角色加入 `pg_monitor`。

```ini
shared_preload_libraries = 'pgnodemx'
```

```sql
CREATE EXTENSION pgnodemx;
SELECT cgroup_mode(), current_setting('pgnodemx.cgroup_enabled');
SELECT * FROM proc_loadavg();
SELECT * FROM proc_meminfo();
```

### cgroup 与其他数据来源

在 cgroup v2 环境中，下面的查询分别显示控制器路径、当前内存用量和各项内存统计。选择指标文件前请先检查运行模式。未委派控制器时，扩展可能停用 cgroup 指标，其他数据来源仍可使用。

```sql
SELECT controller, path FROM cgroup_path();
SELECT cgroup_scalar_bigint('memory.current');
SELECT * FROM cgroup_setof_kv('memory.stat');
```

- `proc_diskstats`、`proc_network_stats` 和 `proc_pid_stat` 从 `/proc` 读取操作系统及 PostgreSQL 进程的计数器。
- `fsinfo` 返回文件系统统计，`envvar_text` 读取服务进程的环境变量。
- `pgnodemx.containerized` 默认自动判断是否运行在容器内。`pgnodemx.cgrouproot` 默认为 `/sys/fs/cgroup`。Kubernetes Downward API 通过 `pgnodemx.kdapi_path` 读取数据（默认 `/etc/podinfo`）。目录不可访问时，扩展会停用该数据来源。
- 可选的 cgroup v2 子树管理仍处于测试阶段。使用它需要委派控制器，并在启动时启用 `pgnodemx.subtree_enabled`。`set_subtree` 可以移动当前后端所属的子树，普通角色需要单独授予函数执行权限。
