## 用法

来源：

- [README.md](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/README.md)
- [pg_uri_rs.control](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/pg_uri_rs.control)
- [Cargo.toml](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/Cargo.toml)
- [src/uri.rs](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/src/uri.rs)
- [docs/upgrading.md](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/docs/upgrading.md)
- [sql/pg_uri_rs--1.0.0--1.0.1.sql](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/sql/pg_uri_rs--1.0.0--1.0.1.sql)
- [sql/pg_uri_rs--1.0.1--2.0.0.sql](https://github.com/mrl5/pg_uri_rs/blob/0c5c6bc3e40b4d63593a10443e958db1ef32b81b/sql/pg_uri_rs--1.0.1--2.0.0.sql)

`pg_uri_rs` 在输入时校验 URI 语法，为 PostgreSQL 18 和 19 提供可排序的 `uri` 类型。安装服务端文件后，对数据库有 `CREATE` 权限的角色可以启用这个可信扩展，无需重启。

```sql
CREATE EXTENSION pg_uri_rs;
SELECT uri_host(u) AS host, uri_normalize(u) AS normalized
FROM (VALUES ('http://example.org:80/docs'::uri)) AS links(u);
```

`uri_host` 提取主机名。`uri_normalize` 移除 HTTP 默认端口，得到 `http://example.org/docs`。两个函数均支持并行查询。

这个 Rust 移植版与 `uri` 扩展有同名类型和函数，安装时应避免使用同一个模式。迁移存量数据或唯一键前，应核对规范化结果和空路径的处理差异。

### 1.0.0 中的重复查询参数

升级脚本会替换旧的单参数函数 `uri_query_json`。执行 `ALTER EXTENSION pg_uri_rs UPDATE` 前先检查依赖它的视图。默认每个键只保留最后一个值。指定 `multi_value => true` 可按原顺序保留全部值，单个值也放入数组。

```sql
SELECT uri_query_json('https://example.org/?k=a&k=b'::uri, multi_value => true);
```

### 升级到 2.0.0

2.0.0 改变了 `uri` 值的排序规则。先清点所有使用旧排序规则的 B-tree 索引，包括表达式索引、多列索引和支撑约束的索引。为锁等待与额外磁盘空间做好准备。在替换动态库之前停止业务流量。安装配套 SQL 文件，执行 `ALTER EXTENSION pg_uri_rs UPDATE TO '2.0.0'`，再使用新库对所有受影响的索引执行 `REINDEX`，完成后才能恢复查询。

端口号超出整数范围时，`uri_port_text` 也能以文本形式返回端口。`uri_unescape` 现在保留原文中的换行符。设置 `break_conversion => true` 后，百分号编码的换行符会转换为 CRLF。
