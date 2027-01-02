## 用法

来源：

- [README.md](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/README.md)
- [brindle.control](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/brindle.control)
- [Cargo.toml](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/Cargo.toml)
- [src/lib.rs](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/src/lib.rs)
- [src/index_am/opclass.rs](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/src/index_am/opclass.rs)
- [CHANGELOG.md](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/CHANGELOG.md)
- [sql/brindle--0.5.0--0.5.1.sql](https://github.com/adriendinzey/Brindle/blob/67a1ebaad3b479868b6be2f8e03b745dcd19604b/sql/brindle--0.5.0--0.5.1.sql)

`brindle` 在 HNSW 近似搜索遍历期间应用元数据过滤条件。0.5.0 能直接为 `real[]` 建立索引，无需 pgvector。上游持续集成覆盖 PostgreSQL 16 和 17。该扩展仍处于实验阶段，建议在独立数据库中评估。

安装匹配的服务端文件后，拥有数据库 `CREATE` 权限的角色可以安装这个可信扩展，无需预加载或重启。

```sql
CREATE EXTENSION brindle;
CREATE TABLE products (id integer PRIMARY KEY, tenant integer,
                       status text, embedding real[]);
INSERT INTO products VALUES
  (1, 7, 'active', ARRAY[1, 2]::real[]),
  (2, 8, 'active', ARRAY[1, 1]::real[]);
CREATE INDEX products_ann ON products USING brindle (embedding, tenant, status);
SELECT id FROM products
WHERE tenant = 7 AND status = 'active'
ORDER BY embedding <-> ARRAY[1, 1]::real[]
LIMIT 1;
```

把过滤列作为索引键放在向量列之后。`INCLUDE` 中的列无法参与遍历。查看 `EXPLAIN` 中的 `Index Cond`。如果条件只出现在 `Filter` 中，就会在搜索结束后才过滤。小表可能使用顺序扫描。

文本、UUID 和枚举键支持在索引内判断相等，日期与时间戳还支持范围条件。依赖近似结果前，应与精确扫描比对召回率。`brindle_hybrid()` 函数可融合全文检索与向量检索的排名。

### 0.5.1 的重复向量处理

安装新包后，在每个使用该扩展的数据库执行 `ALTER EXTENSION brindle UPDATE` 并重新连接。0.5.1 修复了重复向量导致的漏查。使用默认索引设置时，检查是否有超过 30 行共用相同向量。若建索引时 `m` 小于 16，则使用 `2 * m` 作为阈值。对受影响的索引执行 `REINDEX` 并复查召回率。
