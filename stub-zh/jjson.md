## 用法

来源：

- [README.md](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/README.md)
- [jjson_postgres/README.md](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/jjson_postgres/README.md)
- [jjson_postgres/jjson.control](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/jjson_postgres/jjson.control)
- [jjson_postgres/jjson--0.1.0.sql](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/jjson_postgres/jjson--0.1.0.sql)
- [jjson_postgres/test.sql](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/jjson_postgres/test.sql)
- [jjson_postgres/install.sh](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/jjson_postgres/install.sh)
- [jjson_postgres/lookup.c](https://github.com/jonweiwei/jjson/blob/832554893640e0dbadaddd428b84230f77b06900/jjson_postgres/lookup.c)

`jjson` 0.1.0 从保存在 `bytea` 中的 JJSON 二进制格式读取顶层字段，使用 C 编写的 PostgreSQL 入口和 Rust 目录解析器。所审阅仓库展示了 PostgreSQL 18 用法，尚无正式发布，也未提供明确的许可证授权。

### 启用与读取

安装匹配的库和扩展文件后，由超级用户启用这一可重定位扩展。无需预加载或重启服务器。

```sql
CREATE EXTENSION jjson;
CREATE TABLE documents (id bigint PRIMARY KEY, payload bytea NOT NULL);
ALTER TABLE documents ALTER COLUMN payload SET STORAGE EXTERNAL;

SELECT jjson_get(payload, 'currency') FROM documents WHERE id = 1;
```

使用仓库中独立 Go CLI 生成的 JJSON 字节填充 `payload`；将普通 JSON 文本转换成字节并不会得到 JJSON。应用可直接绑定二进制数据；上游测试中的 `pg_read_binary_file()` 仅用于有权限的测试数据加载。

`jjson_get(bytea, text)` 返回 `jsonb`。字段不存在或参数为 SQL 空值时返回 SQL `NULL`；存储的 JSON 空值仍是 `'null'::jsonb`。该 SQL 函数声明为 `IMMUTABLE STRICT`。键和存储的 JSON 使用 UTF-8，并与数据库编码相互转换。

### 存储与限制

`STORAGE EXTERNAL` 使大值可以保持未压缩状态，便于 C 代码通过 TOAST 分片读取页脚、目录和目标值。它只改变存储策略，不会自动转换已有 JSON/JSONB 文档或重写现有行。

无效页脚、目录、JSON 或编码会报错。此修订尚无 SQL 更新函数或索引访问方法：`jjson_set` 属于后续计划。CLI 的文件更新和整理操作与 PostgreSQL 表更新、维护彼此独立。安装到 PostgreSQL 的库名是 `jjson_lookup`；CLI 并不是扩展安装的可执行文件。
