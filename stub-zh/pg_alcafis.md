## 用法

来源：

- [README.md](https://github.com/alcasha/alcafis/blob/4b00e06bde3a2027e1ba289a9ec77e32265d1851/pg_alcafis/README.md)
- [pg_alcafis.control](https://github.com/alcasha/alcafis/blob/4b00e06bde3a2027e1ba289a9ec77e32265d1851/pg_alcafis/pg_alcafis.control)
- [Cargo.toml](https://github.com/alcasha/alcafis/blob/4b00e06bde3a2027e1ba289a9ec77e32265d1851/pg_alcafis/Cargo.toml)
- [README.md](https://github.com/alcasha/alcafis/blob/4b00e06bde3a2027e1ba289a9ec77e32265d1851/README.md)
- [LICENSE](https://github.com/alcasha/alcafis/blob/4b00e06bde3a2027e1ba289a9ec77e32265d1851/LICENSE)

匹配指纹细节点并转换模板格式。

### 启用与使用

```sql
CREATE EXTENSION pg_alcafis;
```

项目 0.1.1 所带的扩展 crate 版本为 0.1.0。源码特性覆盖 PostgreSQL 15–19，参考二进制包对应 16。安装匹配的文件后由超级用户启用。`alcafis_match` 比较两个模板值，`alcafis_identify_format` 识别模板格式。限制生物识别模板的访问权限。
