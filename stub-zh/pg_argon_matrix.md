## 用法

来源：

- [README.md](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/README.md)
- [pg_argon_matrix.control](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/pg_argon_matrix.control)
- [Cargo.toml](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/Cargo.toml)
- [lib.rs](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/pg_argon_matrix/src/lib.rs)
- [LICENSE-MIT](https://github.com/wmetcalf/argon-matrix/blob/bbe9f53d64ca69a89d6d2914b41dd4ab92bc101e/LICENSE-MIT)

在 PostgreSQL 内对 JSON 文档运行 Argon Matrix 检测规则。

### 启用与使用

```sql
CREATE EXTENSION pg_argon_matrix;
SELECT am_version();
```

按源码给出的 PostgreSQL 16 流程安装。Cargo 还声明了 13–18 的构建特性。`am_match` 检查规则集是否匹配 JSON 文档，`am_scan` 返回检测结果。各后端缓存规则编译结果。按规则和文档的敏感程度限制输入访问。
