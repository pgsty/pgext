## 用法

来源：

- [pg_wildcard/README.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/README.md)
- [pg_wildcard/pg_wildcard.control](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/pg_wildcard.control)
- [pg_wildcard/Cargo.toml](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/Cargo.toml)
- [docs/sql-api.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/docs/sql-api.md)
- [docs/fdw.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/docs/fdw.md)
- [docs/operations.md](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/docs/operations.md)
- [pg_wildcard/sql/pg_wildcard--0.2.3--0.2.4.sql](https://github.com/f1b0-gh/pg_wildcard/blob/99a15121f8ba0ae67e1c1db1c2dccf156414deb1/pg_wildcard/sql/pg_wildcard--0.2.3--0.2.4.sql)

`pg_wildcard` 0.2.4 用通配符和正则表达式搜索遥测数据。默认的 PostgreSQL 19 构建支持通过 Quickwit 筛选候选项，再由 PostgreSQL 复查原始消息。要生成 ClickHouse SQL 并使用只读的 `wildcard_fdw`，需启用 `antalya`。

### 本地字符串搜索

扩展不受信任且不可重定位，需要超级用户安装。上游没有为普通用法规定共享预加载或服务器重启。

```sql
CREATE EXTENSION pg_wildcard;
SELECT wc_match('https://example.org/admin', '*/admin', 'raw');
SELECT wc_match('GET /%77p-ADMIN/a.PHP', '*/wp-admin/*.php', 'decoded');
SELECT * FROM wc_indicator('hxxps://Login.Evil[.]com/');
SELECT wc_explain('*/wp-admin/*.php', 'wildcard', 'decoded');
```

转换视图包括 `raw`、`lower`、`decoded`、`revdomain` 和 `winpath`。`wc_match`、`wc_like`、`wc_regex` 匹配文本，`wc_regex_bytes` 处理字节。`wc_url_decode` 保留解码后的字节，`wc_view` 则生成显示文本。`wc_explain` 描述保守的候选集合，最终匹配仍须由精确谓词判定。正则语义遵循所支持的 RE2 方言。

### 远程查询与数据湖元数据

`wc_ch_predicate` 等辅助函数返回 SQL，由调用者自行执行；其可选过滤表达式属于受信任 SQL 片段。`wc_lake_index`、`wc_lake_file` 和 `wc_lake_gram` 保存导入的剪枝元数据，候选文件始终需要精确复查，覆盖不足时必须扩大扫描范围。

`wildcard_fdw` 需要 Antalya 端点、带有 `bearer_token` 的用户映射、兼容的标量列以及 UTF-8 PostgreSQL 数据库。普通 ClickHouse HTTP 服务可用并不足够。映射对应的身份需要访问源数据及文档规定的查询完成证据，通常来自 `system.query_log`。应保护映射凭据，并独立维护令牌刷新。

包装器下推受支持的谓词，同时保留本地检查。连接和聚合在本地执行，外部表没有本地 PostgreSQL 索引。不支持的排序规则或查询形态会限制下推。即使已经向客户端传输部分行，后续远程错误或完成证据错误仍会令语句失败。

### 资源限制与升级

`pg_wildcard.matcher_cache_entries` 与 `pg_wildcard.matcher_cache_kb` 限制每个后端保留的模式缓存，`wc_matcher_cache_stats()` 提供统计。这些限制不是后端总内存上限。

从 0.2.0–0.2.3 升级时需保留 Antalya 函数。安装匹配文件时，PostgreSQL 19 使用 `--features antalya`，PostgreSQL 18 使用 `--no-default-features --features pg18,quickwit-native,antalya`。重新连接后执行以下命令。

```sql
ALTER EXTENSION pg_wildcard UPDATE TO '0.2.4';
SELECT wc_backend_enabled('antalya'), wc_backend_enabled('quickwit');
```

使用已有外部表前，确认两个后端均已启用。

可选的批处理和分阶段扫描在 FDW 之外运行，执行、准入限制和清理由调用者负责。FDW 不会自动并行执行查询，也未将压缩作为正式 FDW 选项开放。
