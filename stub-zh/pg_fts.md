## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_fts/pg_fts-1.19.0/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_fts/pg_fts-1.19.0/CHANGELOG.md)
- [pg_fts.control](https://api.pgxn.org/src/pg_fts/pg_fts-1.19.0/pg_fts.control)
- [pg_fts--1.19.0.sql](https://api.pgxn.org/src/pg_fts/pg_fts-1.19.0/pg_fts--1.19.0.sql)
- [pg_fts--1.18.8--1.19.0.sql](https://api.pgxn.org/src/pg_fts/pg_fts-1.19.0/pg_fts--1.18.8--1.19.0.sql)
- [README.md](https://api.pgxn.org/src/pg_fts/pg_fts-1.18.7/README.md)
- [pg_fts.control](https://api.pgxn.org/src/pg_fts/pg_fts-1.18.7/pg_fts.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_fts/pg_fts-1.18.7/CHANGELOG.md)
- [pg_fts--1.18.7.sql](https://api.pgxn.org/src/pg_fts/pg_fts-1.18.7/pg_fts--1.18.7.sql)
- [pg_fts--1.18.6--1.18.7.sql](https://api.pgxn.org/src/pg_fts/pg_fts-1.18.7/pg_fts--1.18.6--1.18.7.sql)

`pg_fts` 1.19.0 通过专用 fts 倒排索引提供 BM25/BM25F 排序的全文检索。支持 PostgreSQL 17、18 与 19；19 使用 19.0 正式版测试。控制文件标记可信且可重定位，基本功能无需共享预加载；新会话首次排名查询的正确规划须满足下文的预加载要求。

### 检索与排序

```sql
CREATE EXTENSION pg_fts;
CREATE TABLE docs (id bigint, body text);
CREATE INDEX docs_fts ON docs USING fts (to_ftsdoc('english', body));
SELECT id FROM docs
 WHERE to_ftsdoc('english', body) @@@ to_ftsquery('english', 'quick fox')
 ORDER BY to_ftsdoc('english', body) <=> to_ftsquery('english', 'quick fox')
 LIMIT 10;
SELECT fts_merge('docs_fts');
SELECT fts_vacuum('docs_fts');
```

### 对象与查询

`ftsdoc` 与 `ftsquery` 表示分析后的文档和查询。`to_ftsdoc()` 与 `to_ftsquery()` 构造它们；`@@@` 匹配文档，`<=>` 按相关性距离排序。索引 KNN 排序扫描必须包含匹配谓词。查询支持布尔项、短语、前缀、模糊与正则匹配。多列文档支持 BM25F 字段权重。`fts_count()` 与普通计数查询可使用精确的索引计数；`fts_search()` 提供直接排序结果。正则与长模糊项加速需通过 `trigrams = on` 显式启用。

### 维护与权限

待合并的新插入文档立即可搜索，合并不是可见性的前提。`fts_merge()` 合并分段，`fts_vacuum()` 回收物理空间。二者写入 WAL，需要索引所有权且必须在主库运行。较大的待合并文档可能暂时占用大量空间，批量导入时应定期合并与回收。`fts_search()` 与 `fts_anomalous_docs()` 会暴露索引内容，默认撤销 PUBLIC 权限；仅在明确评估后扩大访问。普通表查询可见性与直接辅助函数访问具有不同的权限边界。

### 升级至 1.10.0

安装匹配文件后执行 `ALTER EXTENSION pg_fts UPDATE TO '1.10.0'`。1.10.0 默认在服务端共享各索引分段的文档长度数组，并提供 `fts_shared_doclen_stats()` 查看共享缓存。超级用户可用 `pg_fts.shared_doclen` 切换此路径；共享内存不可用时回退到后端私有副本。没有磁盘格式变化，也不要求 REINDEX。旧版删除后排序和倒排块边界修复仍然包含在本版中；规划内存时应区分共享缓存与回退副本。

### 1.11.0 版本

1.11.0 修复结果错误及并发插入、VACUUM、合并故障。排序遍历按块上界优先处理，`pg_fts.bestfirst` 默认启用。索引格式不变，SQL 升级不新增对象。仅为升级不必重建索引，但 REINDEX 可以修复旧缺陷已遗留或丢失的索引项。

### 1.12.0 版本

1.12.0 在各后端缓存分段词典索引，计入 `pg_fts.doclen_cache_mb` 预算；放不下的分段回退到页链查找。修改该预算现可生效，无需等待分段目录变化。本版不改变索引格式，不新增 SQL 对象，也不要求 REINDEX。缓存重建期间的取消或错误可能导致内存一直保留到该后端退出；这一已知限制不改变查询结果。

### 复合邻近查询与 1.13.0 修复

查询新增无序邻近 `w/N`、有序邻近 `p/N`、精确间隔 `<N>`、相邻 `<->` 和同位置 `<0>`。两侧可以是词项、短语、OR 分组或其他邻近分组；不接受直接作为操作数的 AND/NOT。引号短语保留被移除停用词留下的间隔。带排序的前缀、模糊和正则查询现会包含全部匹配行，待合并文档也参与排序；仅通过扩展项匹配的文档仍可能得零分，因为评分依据字面查询词项。

本版修复畸形二进制查询导致的崩溃、非 ASCII 模糊匹配错误，以及并发合并期间位置扫描的重复释放。安装匹配文件后执行 `ALTER EXTENSION pg_fts UPDATE TO '1.13.0'`；索引格式不变，无需例行 REINDEX。

### 1.14.0 的清理与写入负载修复

1.14.0 用 `maintenance_work_mem` 限制倒排记录清理批次，并在并行 VACUUM 中跳过索引尾部截断。暂未释放的空间仍可复用，之后可由非并行 VACUUM 或 `fts_vacuum()` 回收。新增的 `fts_matchsel` 估算器改善排序检索的执行计划选择。`pg_fts.pending_flush_threshold` 默认在待合并文档达到 20000 时触发刷新，设为 0 则禁用；插入路径只尝试获取维护锁，不等待锁释放。

安装匹配文件后执行 `ALTER EXTENSION pg_fts UPDATE TO '1.14.0'`，更新匹配操作符的估算函数。索引格式不变，无需例行 REINDEX。

### 1.14.1 计数与维护修复

1.14.1 修复精确计数快路径误用部分索引、无效索引或当前快照不可用的新索引的问题，并纠正待合并文档导致的选择率估计偏差。VACUUM 在不能取得尾部截断所需的锁时不会继续搬移尾部页面，避免并发读负载下索引反而增长；内存批次限制也覆盖关闭文档长度旁表的配置。安装匹配文件后执行 `ALTER EXTENSION pg_fts UPDATE TO '1.14.1'`。从 1.14.0 升级不改变 SQL 对象或索引格式，无需例行 REINDEX。

### 1.14.2：重建曾由 1.11.0 之前版本写入的索引

1.14.2 只调整文档和扩展版本，SQL 升级脚本为空操作。所有曾由 1.10.0 或更早版本写入的索引都应执行 REINDEX：旧版本可能保留已回滚或死亡的待合并记录，造成误匹配，也可能漏掉刷新期间插入的行。原地更新扩展、VACUUM、fts_merge 和 fts_vacuum 都不能修复这些历史状态；少量检索词检查正常也不能证明索引完整。仅由 1.11.0 及以后版本创建和写入的索引不需要这项历史修复。

### 1.14.3 修复与尚存的竞争问题

1.14.3 修复频繁并发刷新待合并列表时的排序扫描后端崩溃，以及 BM25 评分器接收过短文档频率数组时的越界读取。同时修正待合并文档频率、部分索引的计划估算及部分布尔查询工作量。安装匹配文件，替换仍加载旧库的会话，再执行到 1.14.3 的空操作 SQL 升级。格式和 SQL 对象不变；上述历史 REINDEX 要求仍然适用。

1.14.3 中记录的并发刷新竞争已在 1.15.0 修复：发布段与移除其待合并页面现在通过同一次元页面更新完成，避免该时间窗口内重复返回待合并行或重复计算排序统计值，同时消除了相关崩溃窗口。

### 1.15.1 配置分析器修复

1.15.1 修复配置分析器分块重解析在 16,383 个位置边界处分割 HTML 标记的问题。该版本不改变磁盘索引格式或 SQL 对象，SQL 升级为空操作。对于由 1.15.0 写入且标记跨越该边界的文档，应重新计算存储的 `ftsdoc` 并重建表达式索引。1.14.3 或更早版本产生的数据仍需执行 1.15.0 升级说明中的历史修复。

### 1.16.0 解码与压实修复

1.16.0 校验 frame-of-reference 解码边界，并允许压实包含 tombstone 的单个 packed segment。SQL 升级不增加对象，索引格式不变，因此仅此次升级无需 REINDEX。应替换加载旧库的会话并执行版本化 SQL 升级；受旧版本影响的数据仍需完成上述历史索引及存储 `ftsdoc` 修复。

### 1.17.0 删除排序与 PostgreSQL 19

1.17.0 在 VACUUM 或合并清理墓碑后，从文档计数和平均长度中排除已删除行，使排序逐步接近对现存行执行 REINDEX 的结果。已有分段在清理前保留旧平均值；`fts_index_segments()` 可查看墓碑。替换库文件并执行版本化 SQL 升级。索引格式未改变，但应复核发生删除的索引和评分基线。

### 版本 1.18.0

1.18.0 验证了 PostgreSQL 19.0 支持，并修复启用断言的服务器上因 I/O 缓冲环上下文不当而触发的 autovacuum 工作进程断言失败。此次 sparsemap 更新不改变索引格式或 SQL 对象。部署匹配文件、替换使用旧库的会话后执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.0';`。本次发布不新增 REINDEX 要求；上文针对历史版本的数据及索引修复仍须完成。

### 1.18.1 的宽范围过滤

1.18.1 修复在大型语料上执行宽范围布尔过滤时的内存分配大小错误。此类过滤仍需与匹配集合规模成正比的内存，内存有限时应限制全库过滤的并发量。SQL 对象、评分和磁盘格式不变；从 1.18.0 执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.1'` 无需新增 REINDEX。

### 1.18.3：排名查询规划

1.18.2 与 1.18.3 将符合条件的正向及交换参数顺序的升序距离排序，从位图堆扫描加排序改写为索引有序扫描，恢复基于语料统计的 BM25 顺序；短语查询的三处超大内存分配错误也已修复。全新后端仍可能在加载规划器钩子之前规划第一次排名查询。若包括首次查询在内都必须获得此修复，应将 `pg_fts` 合并到已有 `shared_preload_libraries` 并重启，再用 EXPLAIN 确认计划。

降序排序、选择列表中的距离计算，以及被强制避开索引的查询，仍使用不带语料统计的回退分数。安装匹配文件并执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.3'`；SQL 对象和索引格式均未变化，无新增 REINDEX 要求。上文所述历史数据修复仍须执行。

### 1.18.4：短语查询内存预算

`pg_fts.phrase_pos_budget_mb` 限制短语与 NEAR 查询中每个分段的位置解码内存，默认 256 MB，设为 0 可关闭限制。预计解码超过预算时，查询先按 AND 条件筛选候选，再从堆中复核邻接关系。本版还限制了复核过程中保留的内存，不改变 SQL 对象、索引格式或评分。安装匹配文件、替换加载旧库的会话后执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.4'`，无需新增例行 REINDEX。

### 1.18.5：错误日志中的查询文本

1.18.5 不再让 `to_ftsquery()` 和 `ftsquery` 输入函数把完整搜索文本嵌入解析错误消息；现在只报告通用错误及失败位置。PostgreSQL 仍可能根据 `log_min_error_statement` 和参数日志设置记录失败的 SQL 语句，此修复并不保证语句日志中的内容保密。安装匹配文件，替换仍使用旧库的会话，再执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.5'`。SQL 对象、磁盘格式和评分均未改变，无新增 REINDEX 要求。

### 升级到 1.18.6

1.18.6 修正内置的 sparsemap 实现，SQL 对象、磁盘格式与评分保持一致。安装匹配文件并替换仍加载旧库的会话，再执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.6'`。此补丁无需额外执行 REINDEX。


### 升级到 1.18.7

1.18.7 将内嵌 sparsemap 更新到 5.10.0。相对 1.18.6，SQL 对象、索引格式和评分均未变化，也没有新增 REINDEX 要求。安装匹配文件，替换仍使用旧库的会话，再执行 `ALTER EXTENSION pg_fts UPDATE TO '1.18.7'`。上文针对历史数据的修复要求仍然适用。

### 1.19.0 的变化

先在物理备库安装新库文件，再让旧会话重连并执行 `ALTER EXTENSION pg_fts UPDATE TO '1.19.0'`。新版会索引不含词项的新文档，使否定查询能找到它们。要让仅含停用词或空文本的旧记录也参与检索，需执行 `REINDEX`。写入这类记录后，索引格式升至 5。切勿用 1.14.0 及更早版本打开这些索引。从这些版本升级时须重启服务器。
