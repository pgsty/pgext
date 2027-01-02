## 用法

来源：

- [README.md](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/README.md)
- [extensions/vxpg_cow/vxpg_cow.control](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/vxpg_cow.control)
- [extensions/vxpg_cow/vxpg_cow--0.1.sql](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/vxpg_cow--0.1.sql)
- [extensions/vxpg_cow/00-vxpg-cow.sh](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/00-vxpg-cow.sh)
- [extensions/vxpg_cow/vxpg_cow.c](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/vxpg_cow.c)

`vxpg_cow` 是 Virtax 微虚拟机工作流中的 PostgreSQL 17 原生模块，用于在写时复制分支创建前准备共享页面。使用配套的客户机镜像，或从 `extensions/vxpg_cow` 安装模块。将 `vxpg_cow` 加入 `shared_preload_libraries` 后重启，让主进程注册钩子。在测试客户机中以超级用户执行以下语句。

```sql
CREATE EXTENSION IF NOT EXISTS vxpg_cow;
SELECT vxpg_cow_stats();
```

主项目 1.7.0 随附的扩展 SQL 版本为 0.1。统计函数读取当前分支状态。页面准备和分支协调应由配套客户机流程管理。应用到运行中的数据库前，先在隔离环境验证。
