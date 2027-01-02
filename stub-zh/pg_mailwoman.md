## 用法

来源：

- [README.md](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/README.md)
- [pg_mailwoman.control](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/pg_mailwoman.control)
- [LICENSE](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/LICENSE)
- [Cargo.toml](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/Cargo.toml)
- [META.json](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/META.json)
- [src/lib.rs](https://github.com/mailwoman/pg_mailwoman/blob/a2622300455824e3520b0ef4bd30a837c6d0d337/src/lib.rs)

`pg_mailwoman` 在 PostgreSQL 14–18 上规范化地址大小写，并离线解析邮政地址。安装 pgrx 扩展包后，以超级用户身份创建扩展。无需预加载。只有独立的地理编码配套组件需要 PostGIS。

### 规范化与解析

大小写规范化无需模型。执行后续语句前，将示例路径替换为包含 `model.mwn1` 和 `model-card.json` 的实际目录，并确保 PostgreSQL 服务账号可以读取这两个文件。

```sql
CREATE EXTENSION pg_mailwoman;
SELECT mw_normalize_address('350 5TH AVE, NEW YORK, NY 10118');
SET mailwoman.model_dir = '/var/lib/mailwoman/weights/en-us';
SELECT mw_model_version();
SELECT mw_parse_address('350 5th Ave, New York, NY 10118', 'en-US');
```

### 更换模型

`mw_parse_address` 返回 `jsonb`，包含地址组成部分、文本范围和词元标签。可选的地区参数默认为 `en-US`。替换模型可能改变结果，因此函数标为 `STABLE`。保存解析结果时一并记录模型版本。升级权重后，重新连接缓存了旧模型的会话，并重新计算已保存的结果。

`mw_normalize_address` 标为 `IMMUTABLE`，适合在规范化文本上建立表达式索引。
