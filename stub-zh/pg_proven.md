## 用法

来源：

- [pg_calipers 0.6.0](https://github.com/devanshuDesai/pg_calipers/blob/80088c0d288f2b7992fe94c625ca33572f2dcaaf/README.md)
- [pg_proven 0.4.0](https://github.com/devanshuDesai/pg_calipers/blob/80caed7eeb4744d982ef511119b19246e674e481/README.md)
- [README.md](https://github.com/devanshuDesai/pg_calipers/blob/b26d97fc7cb7249ef03e53f002374601a92905a1/README.md)
- [pg_proven.control](https://github.com/devanshuDesai/pg_calipers/blob/b26d97fc7cb7249ef03e53f002374601a92905a1/pg_proven.control)
- [Cargo.toml](https://github.com/devanshuDesai/pg_calipers/blob/b26d97fc7cb7249ef03e53f002374601a92905a1/Cargo.toml)
- [src/lib.rs](https://github.com/devanshuDesai/pg_calipers/blob/b26d97fc7cb7249ef03e53f002374601a92905a1/src/lib.rs)
- [src/am.rs](https://github.com/devanshuDesai/pg_calipers/blob/b26d97fc7cb7249ef03e53f002374601a92905a1/src/am.rs)
- [sql/check.sql](https://github.com/devanshuDesai/pg_calipers/blob/b26d97fc7cb7249ef03e53f002374601a92905a1/sql/check.sql)

`pg_proven` 0.1.0 为 `vector` 和 `vector[]` 值提供 `proven` 索引访问方法。所核对源码面向安装 pgvector 的 PostgreSQL 17/18。control 文件及 pgrx SQL 声明定义了需要超级用户安装、不可迁移模式的扩展，无需共享预加载。

### 最近邻查询

```sql
CREATE EXTENSION vector;
CREATE EXTENSION pg_proven;
CREATE TABLE items (id bigint, embedding vector(3), tenant_id integer);
INSERT INTO items VALUES (1, '[1,0,0]', 7), (2, '[0,1,0]', 8);
CREATE INDEX items_proven ON items USING proven (embedding vector_cosine_ops, tenant_id);
SELECT id FROM items WHERE tenant_id = 7
ORDER BY embedding <=> '[1,0,0]'::vector LIMIT 10;
```

默认的 `proven.probes = 0` 和 `proven.recall = 1` 扫描全部列表，并由执行器复核距离。L2 使用 `vector_l2_ops` 与 `<->`，余弦距离使用 `vector_cosine_ops` 与 `<=>`。NULL 向量和余弦零向量不入索引，因此较大的 LIMIT 可能比顺序扫描返回更少行，等距离行的顺序也可能不同。附加的 `int4` 或 `int8` 索引列支持过滤，其他过滤条件在索引扫描后执行。

### 近似检索与向量集合

```sql
SET proven.recall = 0.95;
SELECT * FROM proven_recall('items_proven'::regclass);
RESET proven.recall;
```

小于一的召回率设置根据索引自身数据的测量结果选择列表，不保证新查询或后续插入数据的实际召回率。正数 `proven.probes` 优先于该设置，`proven.k` 可覆盖初始结果预算。向量数组操作符类 `vector_set_l2_ops` 和 `vector_set_cosine_ops` 支持按最近成员排序，以及通过 `vquery_l2` 或 `vquery` 构造的 `==>` 谓词；布尔名称表达成员是否落在给定半径内。不支持内积、halfvec 或 sparsevec。

### 存储与维护

索引页面使用 WAL，参与复制和备份。查询读取 `$PGDATA/pg_proven/` 中派生的 mmap 缓存；缓存可从页面重建，磁盘占用约为索引本体的两倍。VACUUM 清理死亡行并合并插入增量，`proven_fold` 可显式发起合并。跨过合并阈值的插入可能等待合并完成。数据分布显著变化，或索引最初建立在空表上时，应使用 REINDEX 重建。

```sql
SELECT proven_fold('items_proven'::regclass);
```

构建工作内存不受 `maintenance_work_mem` 限制。依赖这一早期实现前，应核对计划并与顺序扫描结果比较。返回的 `ctid` 不适合作为稳定标识符，文档还列出了重排队列中的相关限制。

### 迁移到 pg_calipers

沿用 `pg_proven` 名称的最后一个版本是 0.4.0。项目从 0.5.0 起改名为 `pg_calipers`，无法通过 `ALTER EXTENSION UPDATE` 重命名已安装的扩展。0.6.0 还改变了索引和缓存格式。先从 `pg_indexes` 保存索引定义，核对所有依赖对象，安排维护窗口重新安装并重建索引。将设置、函数和访问方法中的 `proven` 改为 `calipers`。预加载该库的服务器需要重启。原表数据和 pgvector 列可以保留。
