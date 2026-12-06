## 用法

来源：

- [README.md](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/README.md)
- [DEV.md](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/DEV.md)
- [pg_server.control](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/pg_server.control)
- [Cargo.toml](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/Cargo.toml)
- [lib.rs](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/src/lib.rs)
- [worker.rs](https://github.com/Prashanth-000/PG-Not-A-Server/blob/29a3de6a3ba080dfdc2a79c83b3b720fcdf78e5d/src/worker.rs)

`pg_server` 在 PostgreSQL 后台工作进程中运行 HTTP 服务。所核对源码版本为 0.1.0，使用 pgrx 0.20.1，文档给出了 PostgreSQL 17 开发流程。这是实验性应用运行时，尚未找到可验证的许可授权。

### 启动工作进程

安装匹配的库，并在开启预加载之前创建名为 `pg_server` 的数据库。所核对工作进程源码将数据库名写死。保留其他预加载条目，然后重启 PostgreSQL：

```ini
shared_preload_libraries = 'pg_server'
```

工作进程连接该数据库，在回环地址的 8080 端口监听。预加载负责启动工作进程；可选的 SQL 问候函数并非启动机制。服务器启动后才加载库只会给出警告。

### 安装应用

在 `pg_server` 数据库中，使用有权安装相关对象的角色执行上游应用脚本：

```text
\i db/site.sql
```

脚本启用 `pgcrypto`，并创建 `site_code`、`site_data` 模式、路由函数、模板及应用数据结构。工作进程调用 `site_code.handle_request`；缺少应用对象会导致 HTTP 错误。修改数据库中的路由与模板无需重新编译库。

```sql
SELECT method, pattern, handler_fn FROM site_code.routes ORDER BY priority, pattern;
SELECT pid, backend_type, datname FROM pg_stat_activity
WHERE backend_type = 'pg_server';
```

### 运行边界

HTTP 线程将任务交回 PostgreSQL 工作进程执行 SPI 访问。应用代码和数据库权限应由管理员控制。文档中的端点是本地 HTTP，并未建立公网 TLS 或生产认证部署方案。备份两个应用模式，重新执行上游恢复脚本前先审阅其内容。数据库不存在或端口被占用都会阻止启动；修复后再重启相应实例。
