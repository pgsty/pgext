## 用法

来源：

- [Version 0.2.0](https://github.com/lingguang-ai/pg_gse/releases/tag/v0.2.0)
- [README.md](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/README.md)
- [Cargo.toml](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/Cargo.toml)
- [pg_gse.control](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/pg_gse.control)
- [lib.rs](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/src/lib.rs)
- [CHANGELOG.md](https://github.com/lingguang-ai/pg_gse/blob/v0.2.0/CHANGELOG.md)

`pg_gse` 0.2.0 使用原生 Rust 分词器处理中文和多语言文本。它提供 PostgreSQL 全文检索解析器和配置，并可通过 `pg_textsearch` 使用 BM25 排序。上游源码支持 PostgreSQL 15–19。

### 分词与检索

```sql
CREATE EXTENSION pg_gse;
SELECT * FROM gse_tokenize('我爱自然语言处理', 'precise');
SELECT to_tsvector('public.gse_chinese', '自然语言处理');
```

### 词典与预加载

以超级用户安装。`gse` 解析器和 `gse_chinese` 配置无需预加载 `pg_gse`。使用 `pg_gse.t2s` 将繁体字归一化为简体字后检索。修改 `pg_gse_custom_word` 与 `pg_gse_stop_word` 后，其他会话通过失效消息在提交后感知变化。可选的预加载启用共享内存路径。只向词典维护角色授予这两张表的写权限。

使用 BM25 时遵循 `pg_textsearch` 自身的预加载和重启要求。扩展对象不在搜索路径上时，显式指定配置所在的模式。
