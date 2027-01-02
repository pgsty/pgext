## 用法

来源：

- [README.md](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/README.md)
- [pg_index_waste.control](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/pg_index_waste.control)
- [INSTALL.md](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/CHANGELOG.md)
- [pg_index_waste--0.2.0.sql](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/pg_index_waste--0.2.0.sql)
- [pg_index_waste--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_index_waste/blob/a849dcab8cc612032f8355cc67c0568966e5c91e/pg_index_waste--0.1.0--0.2.0.sql)

`pg_index_waste` 筛查无效、重复和疑似闲置的索引，说明统计数据的局限。安装适用于 PostgreSQL 14 及以上版本的 SQL 文件，以超级用户身份执行示例。扩展本身无需预加载或重启。

```sql
CREATE EXTENSION pg_index_waste;
SELECT * FROM index_waste_text(interval '30 days');
```

参数指定希望观察的时间窗口。删除索引前应核对统计重置时间、周期性负载和约束用途。读取者需要报告函数的 `EXECUTE` 权限。要用 `index_waste_bloat(oid)` 实测膨胀，还需安装 `pgstattuple` 并授予调用 `pgstatindex()` 的权限。该扫描会增加 I/O。`index_waste_command()` 只打印建议。

### 升级到 0.2.0

安装新文件后，从 0.1.0 升级时执行 `ALTER EXTENSION pg_index_waste UPDATE TO '0.2.0'`。定期调用 `index_waste_sample()` 记录历史，用 `index_waste_scans_still(interval)` 查看同一统计周期内扫描次数保持不变的时长。`index_waste_prune(interval)` 默认保留 90 天的样本。
