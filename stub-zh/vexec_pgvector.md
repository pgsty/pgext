## 用法

来源：

- [modules/vexec_pgvector/vexec_pgvector--1.0--1.1.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/vexec_pgvector--1.0--1.1.sql)

- [modules/vexec_pgvector/README.md](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/README.md)
- [modules/vexec_pgvector/vexec_pgvector--1.0.sql](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/vexec_pgvector--1.0.sql)
- [README.md](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/README.md)
- [modules/vexec_pgvector/vexec_pgvector.control](https://github.com/igor-suhorukov/pg_vexec/blob/32f5700ac8393b57be24459bfcb8373410ea97b6/modules/vexec_pgvector/vexec_pgvector.control)

`vexec_pgvector` 是 PostgreSQL 19 上 `vexec` 向量化执行器的配套模块。它声明底层扩展函数的行为，让批量执行复用这些函数。

### 核心用法

```ini
shared_preload_libraries = 'vexec,vexec_pgvector'
vexec.mode = auto
```

```sql
SELECT * FROM vexec_pgvector.declarations();
SELECT * FROM vexec.declared_calls();
```

### 运行边界

在每个参与节点预加载 `vexec` 和 `vexec_pgvector` 并重启，预加载顺序不限。通过 `vexec.mode` 启用向量化执行。`CREATE EXTENSION vexec_pgvector` 只安装可选的检查接口，依赖底层 `vector` 扩展，本身不会激活钩子。`vexec.declared_calls()` 显示已绑定的调用。不可迁移的 SQL 对象由超级用户创建。

仅绑定 pgvector 0.8.6 和 0.8.7，其他版本不会获得该包的加速。它通过 fmgr 调用 pgvector 函数并检查维度是否相同；会报错的行回退到 PostgreSQL 求值。它不增加新的向量索引方法。

### 1.1 版本批量查询

1.1加入 `vexec_pgvector.batch_topk`，接收 vector 或 halfvec 数组，在候选关系上执行精确 L2 最近邻查询。返回查询下标、整数候选 ID 与距离，同距离按 ID 排序，忽略 NULL 候选与 ID。扫描遵循调用者权限和行可见性，不新增 ANN 索引。既有安装可使用1.0至1.1升级脚本。
