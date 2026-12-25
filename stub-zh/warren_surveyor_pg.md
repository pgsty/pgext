## 用法

来源：

- [README.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/README.md)
- [warren_surveyor_pg.control](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/warren_surveyor_pg.control)
- [lib.rs](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/src/lib.rs)
- [CHANGELOG.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/CHANGELOG.md)
- [warren_surveyor_pg--0.1.1--0.2.0.sql](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/sql/warren_surveyor_pg--0.1.1--0.2.0.sql)
- [NOTICE](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/NOTICE)
- [Cargo.toml](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-surveyor-pg/Cargo.toml)

`warren_surveyor_pg` 0.2.0 提供 `surveyor` 索引访问方法。其标记索引不存储用户数据，也不会出现在查询扫描中；规划钩子读取现有索引以改进估算，同时启用随附的查询等价改写钩子。

### 核心用法

```sql
CREATE EXTENSION warren_surveyor_pg;
LOAD 'warren_surveyor_pg';
CREATE TABLE survey_demo (id bigint PRIMARY KEY, value text);
CREATE INDEX ON survey_demo USING surveyor (id);
ANALYZE survey_demo;
EXPLAIN (ANALYZE, BUFFERS) SELECT * FROM survey_demo WHERE id = 42;
```

### 运行边界

在表的唯一键上创建标记索引，保留实际的 B-tree/GIN/GiST 索引，并分析表。参与的会话须在规划前载入库；示例用 `LOAD` 启用当前会话。会话预加载可用于后续连接，无须全局重启。安装要求超级用户。

0.2.0 支持 PostgreSQL 14–19，较旧分支至少需要 14.19、15.14、16.10 或 17.6。规划器现在还能检查哈希、SP-GiST 和 BRIN 索引。请在有代表性的负载下比较规划耗时、缓冲区读取量、行数估计和查询结果。

安装新库并执行 `ALTER EXTENSION warren_surveyor_pg UPDATE TO '0.2.0'`。从 0.1.1 升级只更新版本，SQL 对象保持不变。新开会话以载入新代码。如果库已加入 `shared_preload_libraries`，需重启服务。新版可选 MIT 或 Apache 2.0 许可，旧版仍沿用原 GPL 许可。

在 PostgreSQL 14 和 15 上，修改标记索引涉及的列会阻止 HOT 更新，16 起不再受此限制。超级用户可用 `warren_surveyor_pg.planning_read_limit` 降低规划时的读取预算。
