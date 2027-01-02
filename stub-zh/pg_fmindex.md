## 用法

来源：

- [README.md](https://github.com/Vinnu124/pg_fmindex/blob/81c2ec050c66a95e49635baa115482fc27fb770a/README.md)
- [pg_fmindex.control](https://github.com/Vinnu124/pg_fmindex/blob/81c2ec050c66a95e49635baa115482fc27fb770a/pg_fmindex.control)
- [Cargo.toml](https://github.com/Vinnu124/pg_fmindex/blob/81c2ec050c66a95e49635baa115482fc27fb770a/Cargo.toml)
- [sql/access_method.sql](https://github.com/Vinnu124/pg_fmindex/blob/81c2ec050c66a95e49635baa115482fc27fb770a/sql/access_method.sql)
- [src/lib.rs](https://github.com/Vinnu124/pg_fmindex/blob/81c2ec050c66a95e49635baa115482fc27fb770a/src/lib.rs)

`pg_fmindex` 提供 `fmindex` 索引访问方法，用于单个 `text` 或 `varchar` 列的子串与等值检索。针对 PostgreSQL 16–19 编译 Rust 扩展，由超级用户在目标数据库中启用，无需预加载或重启。

```sql
CREATE EXTENSION pg_fmindex;
CREATE TABLE reviews (body text);
INSERT INTO reviews VALUES ('A good read'), ('A waste of time');
CREATE INDEX reviews_body_fm ON reviews USING fmindex (body);
SELECT body FROM reviews WHERE body ILIKE '%waste of time%';
```

当前为测试版。部署前请用有代表性的数据评估建索引时间和磁盘开销。小表仍可能使用顺序扫描。索引所有者可用 `fmindex_stats` 检查待处理行，批量导入后可用 `fmindex_compact` 请求合并。
