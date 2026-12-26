## 用法

来源：

- [pg/README.md](https://github.com/devanshuDesai/bitbm25/blob/efbd550560be900f8eb33016d2bd2dcb95819b6a/pg/README.md)
- [pg/pg_bitbm25.control](https://github.com/devanshuDesai/bitbm25/blob/efbd550560be900f8eb33016d2bd2dcb95819b6a/pg/pg_bitbm25.control)
- [pg/Cargo.toml](https://github.com/devanshuDesai/bitbm25/blob/efbd550560be900f8eb33016d2bd2dcb95819b6a/pg/Cargo.toml)
- [META.json](https://github.com/devanshuDesai/bitbm25/blob/efbd550560be900f8eb33016d2bd2dcb95819b6a/META.json)
- [pg/sql/pg_bitbm25--0.1.0--0.1.1.sql](https://github.com/devanshuDesai/bitbm25/blob/efbd550560be900f8eb33016d2bd2dcb95819b6a/pg/sql/pg_bitbm25--0.1.0--0.1.1.sql)

`pg_bitbm25` 为 PostgreSQL 17 和 18 提供全文索引，按精确的 BM25 分数排列命中结果。0.1.1 仍为预览版源码。安装匹配的动态库和 SQL 文件后由超级用户启用，无需预加载或重启。

```sql
CREATE EXTENSION pg_bitbm25;
CREATE TEMP TABLE posts (id int, body text);
INSERT INTO posts VALUES (1, 'apple pear'), (2, 'grape'), (3, 'apple grape');
CREATE INDEX posts_search ON posts USING bitbm25 (body)
  WITH (tokenizer = 'unicode', stemmer = 'en');
SELECT id, bitbm25.score(ctid) AS score
FROM posts
WHERE body ==> 'apple AND NOT grape'
ORDER BY score DESC
LIMIT 10;
```

`==>` 运算符执行 TINQL 表达式，只有第 1 行命中。没有匹配的 `bitbm25` 索引时查询会报错。在搜索查询中读取 `bitbm25.score(ctid)`。更新后 `ctid` 可能变化，应用应另存稳定的主键。
