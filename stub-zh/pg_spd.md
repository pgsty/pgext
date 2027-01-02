## 用法

来源：

- [README.md](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/README.md)
- [crates/extension/pg_spd.control](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/crates/extension/pg_spd.control)
- [Cargo.toml](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/Cargo.toml)
- [crates/extension/Cargo.toml](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/crates/extension/Cargo.toml)
- [crates/extension/src/lib.rs](https://github.com/youyuanwu/pg_spd/blob/88ac957dcd64396aeeb783c691bbedd441dd5aee/crates/extension/src/lib.rs)

`pg_spd` 用于观测指定表空间的页面 I/O。仅在可丢弃的测试集群中使用项目提供的 PostgreSQL 19 存储管理器补丁。安装匹配的模块，将 `pg_spd` 加入 `shared_preload_libraries`，先把 `pg_spd.tablespace_oid` 设为零并重启。以超级用户身份启用诊断函数并查看计数器。

```sql
CREATE EXTENSION pg_spd;
SELECT * FROM pg_spd_smgr_stats() WHERE calls > 0;
```

零表示关闭路由，查询可能返回空集。将 `pg_spd.tablespace_oid` 改为专用用户表空间的实际 OID，重启后再在其中创建测试表。临时关系绕过适配器。默认适配器仍使用原生存储，单独启动 SPDK 服务不会切换路由。
