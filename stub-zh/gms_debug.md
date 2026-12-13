## 用法

来源：

- [gms_debug.control](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_debug/gms_debug.control)
- [gms_debug--1.0.sql](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/contrib/gms_debug/gms_debug--1.0.sql)
- [gms_debug.html](https://docs.opengauss.org/en/docs/7.0.0/extension_reference/extension_reference/server/gms_debug.html)
- [License](https://github.com/opengauss-mirror/openGauss-server/blob/1bd6e6cb9e22da001397723c9e197099d0c7a091/License)

`gms_debug` 1.0 在单机 openGauss 中提供服务端 PL/SQL 调试。它需要 openGauss 调试运行时及 `gs_role_pldebugger` 权限；这里不声明支持上游 PostgreSQL。

### 双会话工作流

由管理员安装扩展：

```sql
CREATE EXTENSION gms_debug;
```

目标会话初始化调试器，并保持连接：

```sql
SELECT * FROM gms_debug.initialize('demo_debug');
```

第二个已授权的调试会话连接该标识：

```sql
SET behavior_compat_options = 'proc_outparam_override';
SELECT * FROM gms_debug.attach_session('demo_debug');
```

向 `gms_debug.set_breakpoint` 提供程序信息和行号，再通过 `gms_debug.continue` 继续执行并获取停止信息。`gms_debug.get_runtime_info` 返回当前行、栈深度及停止原因。调试端用 `gms_debug.detach_session` 结束连接，目标端可用 `gms_debug.debug_off` 关闭调试。

### 权限与限制

管理员应只向指定运维人员授予调试角色。调试会控制其他会话并可能暂停其工作，应使用专用诊断会话。调试端必须设置兼容性选项。文档注明尚不支持诊断跟踪输出、模糊断点和迭代次数参数，也不支持继续事件掩码组合。固定的 `gms_debug` schema 不可重定位。CASCADE 删除会同时移除依赖对象。
