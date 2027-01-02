## 用法

来源：

- [pg_tre--4.6.8--4.6.9.sql](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/sql/pg_tre--4.6.8--4.6.9.sql)
- [README.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/README.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/CHANGELOG.md)
- [pg_tre.control](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/pg_tre.control)
- [sql/pg_tre--4.6.7--4.6.8.sql](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.8/sql/pg_tre--4.6.7--4.6.8.sql)
- [sql/pg_tre--4.6.8.sql](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.8/sql/pg_tre--4.6.8.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/CHANGELOG.md)
- [pg_tre.control](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/pg_tre.control)
- [pg_tre--4.6.6--4.6.7.sql](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.7/sql/pg_tre--4.6.6--4.6.7.sql)
- [README.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/README.md)
- [pg_tre.control](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/pg_tre.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/CHANGELOG.md)
- [pg_tre--4.6.6.sql](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.6/sql/pg_tre--4.6.6.sql)

- [当前版本资料](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/README.md)
- [当前版本资料](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/pg_tre.control)
- [当前版本资料](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/CHANGELOG.md)
- [当前版本资料](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.3/sql/pg_tre--4.6.3.sql)

- [README.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/README.md)
- [pg_tre.control](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/pg_tre.control)
- [sql/pg_tre--4.6.2.sql](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.2/sql/pg_tre--4.6.2.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/CHANGELOG.md)
- [LIMITATIONS.md](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/LIMITATIONS.md)
- [META.json](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/META.json)
- [.github/workflows/ci.yml](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/.github/workflows/ci.yml)
- [库初始化](https://api.pgxn.org/src/pg_tre/pg_tre-4.6.9/src/module.c)

`pg_tre` 4.6.9 提供 `tre` 原生索引访问方法，对文本执行近似正则表达式匹配。上游支持 PostgreSQL 17–19。它利用码点三元组与倒排表缩小候选范围，再到堆表核对匹配。适合需要显式编辑代价的容错标识符、日志消息与词法模式检索。

### 启用与查询

索引写入使用 PostgreSQL 的通用 WAL 机制。从 4.0.0 起，执行 `CREATE EXTENSION` 即可启用，新安装无需设置 `shared_preload_libraries` 或重启。创建扩展要求超级用户，控制文件不标记为可信，也不允许重定位。

```sql
CREATE EXTENSION pg_tre;
CREATE TABLE documents (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  body text NOT NULL
);
INSERT INTO documents (body) VALUES
  ('The PostgreSQL database system'),
  ('The Postgres databse system');
CREATE INDEX documents_body_tre ON documents USING tre (body);
SELECT id, body, body <@> tre_pattern('database', 1) AS distance
FROM documents
WHERE body %~~ tre_pattern('database', 1)
ORDER BY distance ASC NULLS LAST, id;
```

PostgreSQL 19 使用内核正则字符分类器；PostgreSQL 17–18 的 ICU 字符类边界行为可能与原生 PostgreSQL 正则语义不同，具体见上游说明。

### 模式与对象

- `tre_pattern(text)` 使用 `pg_tre.default_max_cost`；`tre_pattern(text, int4)` 显式指定最大代价；五参数形式还可指定插入、删除与替换代价。模式采用 POSIX 扩展正则表达式和 TRE 近似匹配预算。
- `text %~~ tre_pattern` 是可索引的近似匹配谓词；`text <@> tre_pattern` 返回编辑代价，预算内无匹配时返回 NULL。
- `tre_distance`、`tre_similarity`、`tre_amatch`、`tre_amatch_cost` 与 `tre_amatch_detail` 提供匹配及兼容函数。
- 索引操作符族也支持 LIKE、ILIKE、正则与等值谓词，并进行堆表复核。独立命名的三元组函数可与 `pg_trgm` 共存；`pg_tre` 不再安装 3.0 中删除的冲突三元组操作符。

索引通过 `tre_text_ops` 接受一个文本列，支持表达式和部分索引，不支持仅索引扫描。短模式、较大编辑预算与缺少字面的正则可能产生大量候选；应检查实际执行计划，并保留取消机制和查询时间限制。

### 维护与限制

`fastupdate` 必须为 true；关闭它现在会被拒绝，因为直接写入路径无法保持索引格式。已有关闭设置的索引仍可打开，但插入会走待合并列表。`pending_list_limit` 单位为 KiB，默认 0 表示不限制。正值会在越过阈值时触发同步合并，由当前插入后端承担工作；已有合并正在执行时，列表可能暂时超过该值。

`pg_tre.min_trigram_freq` 必须保持为 1。以前大于 1 的值会省略稀有倒排条目，可能漏掉结果；现在这类设置会被拒绝。不可信模式应保留有限的正则状态数、编译和匹配时间。索引构建使用 tuplesort 和临时磁盘，内存由 maintenance_work_mem 控制；安排大型构建前应先估算规模。

```sql
SELECT * FROM tre_estimate_index_build('documents'::regclass, 2);
SELECT * FROM pg_tre_index_pending('documents_body_tre'::regclass);
SELECT * FROM pg_tre_index_check('documents_body_tre'::regclass, 2);
```

`pg_tre_index_check` 比较索引与顺序扫描结果。每个样本会执行多次顺序扫描，大表上须限制样本数量。4.5.1 修复了它的搜索路径处理，固定可信查找路径并限定调用名称；以高权限用户运行此辅助函数前应使用修复版本。

### 升级边界

安装匹配文件，确保会话使用新库，再逐库更新：

```sql
ALTER EXTENSION pg_tre UPDATE TO '4.6.3';
```

从 3.x 跨至 4.x 时，索引页格式虽然不变，WAL 记录类型却不兼容。替换库前必须干净停库；物理备库不能与主库运行不同主版本的扩展，须在主库升级后从新的基础备份重建，此边界不支持滚动升级。还须移除旧的 `wal_consistency_checking = 'pg_tre'` 设置，否则 4.x 无法启动；如需一致性检查，上游建议使用 `wal_consistency_checking = 'all'`。

4.4 写入格式 11，并可读取格式 6–10。从这些格式升级无须例行重建；可选的 REINDEX 用于获得新的密集倒排表示。经过 4.4+ 写入后降级到 4.3，需要按旧格式重建受影响索引。更早版本的升级可能跨越其他边界，应检查更新日志。

所有以大于 1 的 min_trigram_freq 构建的索引都必须 REINDEX；安装修复无法补回已省略的倒排条目。4.5 还会在此前受影响版本的索引上关闭过期的 SuRF 加速，立即恢复正确性；如需重新获得该加速，可选择重建。4.5.0 升至 4.5.1 不改变格式或普通查询行为，无须额外 REINDEX。含已删除元组 bloom 选项的旧索引定义，重建前仍须修正。

### 4.5.2 正则表达式修复

4.5.2 修复换行模式 `(?n)` 中的锚点和否定字符类，不改变索引格式；从 4.5.1 升级不需要额外 REINDEX。从更早的受影响版本升级时，仍须遵守上面的 WAL 迁移及遗漏倒排项重建要求。

```sql
SELECT E'a\nfoo' %~~ tre_pattern('(?n)^foo', 0) AS line_start,
       E'foo\n' %~~ tre_pattern('(?n)foo$', 0) AS line_end,
       E'\n' %~~ tre_pattern('(?n)[^x]', 0) AS negated_class;
```

预期结果依次为 true、true、false。修复同时作用于匹配函数和索引复核；未启用换行模式的模式保持原有行为。

### 4.5.3 安全修复

当近似模式包含大量可达状态时，TRE 的固定工作列表可能溢出，导致后端崩溃，继而触发 postmaster 重启集群中的其他后端。4.5.3 在现有模式限制内动态扩展该列表。应安装匹配的库，替换仍使用旧库的会话，并将扩展 SQL 更新到 4.5.3。本补丁不改变磁盘格式，也不新增 REINDEX 要求；上面的旧版本迁移与损坏索引边界仍适用。

### 4.6 系列修复

4.6.0 修正固定重复和字符类的三元组候选提取，4.6.1 改进零编辑代价匹配的提前终止；4.6.2 更新 sparsemap，修复读取游标缓存偏移的校验。这些更新不改变磁盘格式，也不新增 REINDEX 要求。安装匹配的库和 SQL，并替换仍加载旧库的会话；此前 WAL 迁移和遗漏倒排项的重建要求仍适用。


### 4.6.3 Sparsemap 修正

4.6.3 将内置 sparsemap 更新至 5.9.0，修复数据丢失和错误结果路径。本补丁不改变传输或磁盘格式，也不增加 REINDEX 要求。安装匹配文件、替换使用旧库的会话后，执行 `ALTER EXTENSION pg_tre UPDATE`。此前的 WAL 迁移及遗漏 posting 重建要求仍适用。

### 4.6.6 修复重复字符类漏行

4.6.0 至 4.6.5 在字符类位于重复表达式中时可能遗漏匹配行，例如 `a[bc]{2,5}d`。被索引提前排除的行不会进入堆表复核。4.6.6 修复了查询时的提取逻辑，磁盘格式不变，无需 REINDEX。安装匹配的文件后，执行 `ALTER EXTENSION pg_tre UPDATE TO '4.6.6';`。

### 升级到 4.6.7

本版更新内置的 sparsemap 实现以及 PostgreSQL 19 的构建与 CI 覆盖。安装匹配文件后执行 `ALTER EXTENSION pg_tre UPDATE TO '4.6.7'`。4.6.6 至 4.6.7 的磁盘格式未变，无需新增 REINDEX 操作。跨更早的格式版本仍应遵循上述重建要求。

### 4.6.8 的变化

用 1.6.0 至 2.x 创建的索引在 4.1.0 及后续版本上可能误报损坏。安装新文件后执行 `ALTER EXTENSION pg_tre UPDATE TO '4.6.8'`。修复针对旧索引记录的读取方式。从 4.6.7 升级无需 `REINDEX`。升级后仍有报错时应继续排查。

### 旧索引漏查问题

4.6.9 修复了崩溃问题和与 `VACUUM` 并发时可能漏查匹配行的问题。安装新库，让已加载旧库的会话重连，再执行 `ALTER EXTENSION pg_tre UPDATE`。索引格式与 4.6.8 相同。若索引已在合并时丢失条目，使用 `REINDEX` 重建。
