## 用法

来源：

- [项目说明](https://github.com/RekGRpth/pg_mupdf/blob/d04111443519099bc68e3b3fdc55228fd4d16963/README.md)
- [扩展控制文件](https://github.com/RekGRpth/pg_mupdf/blob/d04111443519099bc68e3b3fdc55228fd4d16963/pg_mupdf.control)
- [2.0 安装脚本](https://github.com/RekGRpth/pg_mupdf/blob/d04111443519099bc68e3b3fdc55228fd4d16963/pg_mupdf--2.0.sql)
- [1.0 升级脚本](https://github.com/RekGRpth/pg_mupdf/blob/d04111443519099bc68e3b3fdc55228fd4d16963/pg_mupdf--1.0--2.0.sql)

`pg_mupdf` 在 PostgreSQL 后端进程内调用 MuPDF 将 HTML 转为 PDF。上游测试覆盖 PostgreSQL 9.4 至 19，要求 MuPDF 1.24 及以上版本。

### 基本用法

```sql
CREATE EXTENSION pg_mupdf;

SELECT octet_length(mupdf('<h1>Report</h1>'::text)) AS pdf_bytes;
```

函数返回 `bytea`。用数据库客户端按二进制读取并保存。升级已有 1.0 安装时执行 `ALTER EXTENSION pg_mupdf UPDATE`。2.0 提供 `text` 和 `bytea` 两种输入，前者在有编码的数据库中转为 UTF-8，后者保留原始字节。

### 运行条件

超级用户可用 `pg_mupdf.document_handlers` 限定输入解析器，默认启用 `html,xhtml`。`pg_mupdf.memory_limit` 默认将每次调用限制在 `1GB`，设为 `0` 时取消限制。两个重载默认均向 `PUBLIC` 授予执行权限。
