## 用法

来源：

- [README.md](https://github.com/ShutenOishi/pg_jis/blob/9a24fe689799439148e0bae029a6fdaf7736d692/README.md)
- [pg_jis.control](https://github.com/ShutenOishi/pg_jis/blob/9a24fe689799439148e0bae029a6fdaf7736d692/pg_jis.control)
- [pg_jis--1.0.sql](https://github.com/ShutenOishi/pg_jis/blob/9a24fe689799439148e0bae029a6fdaf7736d692/pg_jis--1.0.sql)
- [docs/install.md](https://github.com/ShutenOishi/pg_jis/blob/9a24fe689799439148e0bae029a6fdaf7736d692/docs/install.md)

`pg_jis` 在导出前检查 UTF-8 文本能否用 JIS X 0208、JIS X 0213:2004 或 CP932 表示。发行包 1.0.0 安装的 SQL 版本是 1.0。请在 PostgreSQL 15–19 的 UTF-8 数据库中以超级用户安装。

```sql
CREATE EXTENSION pg_jis;
SELECT * FROM jis_ext.scan('東京😀', '0208');
SELECT * FROM jis_ext.diagnose_cp932('日A本', 4);
SELECT encode(jis_ext.encode_cp932_fixed('日A', 5), 'hex');
```

`scan` 列出指定字符集无法表示的字符及其位置。第二个检查在最后一个字符处超过四字节限制。末条查询将字段补齐至五字节，尾部两个空格对应十六进制结果 `93fa412020` 的最后两字节。检查时不会自动规范化或替换字符。

调用者需要 `jis_ext` 模式的 `USAGE` 权限以及相应函数的 `EXECUTE` 权限。扩展使用固定模式，无需预加载。
