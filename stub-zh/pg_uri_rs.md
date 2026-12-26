## 用法

来源：

- [README.md](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/README.md)
- [pg_uri_rs.control](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/pg_uri_rs.control)
- [Cargo.toml](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/Cargo.toml)
- [src/uri.rs](https://github.com/mrl5/pg_uri_rs/blob/4833e055582a070c4f8240d4e2373a76391e592a/src/uri.rs)

`pg_uri_rs` 在输入时校验 URI 语法，为 PostgreSQL 18 和 19 提供可排序的 `uri` 类型。安装服务端文件后，对数据库有 `CREATE` 权限的角色可以启用这个可信扩展，无需重启。

```sql
CREATE EXTENSION pg_uri_rs;
SELECT uri_host(u) AS host, uri_normalize(u) AS normalized
FROM (VALUES ('http://example.org:80/docs'::uri)) AS links(u);
```

`uri_host` 提取主机名。`uri_normalize` 移除 HTTP 默认端口，得到 `http://example.org/docs`。两个函数均支持并行查询。

这个 Rust 移植版与 `uri` 扩展有同名类型和函数，安装时应避免使用同一个模式。迁移存量数据或唯一键前，应核对规范化结果和空路径的处理差异。
