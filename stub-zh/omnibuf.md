## 用法

来源：

- [README.md](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/README.md)
- [omnibuf.control](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/omnibuf.control)
- [Cargo.toml](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/Cargo.toml)
- [lib.rs](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/src/lib.rs)
- [pg_type.rs](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/src/pg_type.rs)
- [splice.rs](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/src/splice.rs)
- [LICENSE](https://github.com/omnibuf/omnibuf-postgres/blob/eca715f4f3ac6d29bbfe7f2fed4810d36daeb4fd/LICENSE)

`omnibuf` 在 PostgreSQL 15–19 中存储经校验的 OmniBuf v1 消息。扩展不可迁移，由超级用户安装。从 `jsonb` 转换时会保存字段名，供查询使用具名路径。

```sql
CREATE EXTENSION omnibuf;
SELECT '{"location":{"city":"FRA"}}'::jsonb::omnibuf ->> 'location.city' AS city;
```

消息没有字段名元数据时，可使用 `9.3` 这样的数字路径。从 `bytea` 转换时会校验二进制格式。`omnibuf_splice_*` 函数替换顶层字段并保留无关字段。迁移既有数据前，先与消息生产端做往返测试。
