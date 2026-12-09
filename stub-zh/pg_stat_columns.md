## 用法

来源：

- [README.md](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/README.md)
- [pg_stat_columns.control](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/pg_stat_columns.control)
- [pg_stat_columns--0.9.sql](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/pg_stat_columns--0.9.sql)
- [LICENSE](https://github.com/milenblagojevic/pg_stat_columns/blob/6bbd9598f349375be682859f9b22481505f2fe89/LICENSE)

在 PostgreSQL 19 上收集列级语句和行统计。

### 启用与使用

```sql
CREATE EXTENSION pg_stat_columns;
SELECT * FROM pg_stat_columns LIMIT 10;
```

将 `pg_stat_columns` 加入 `shared_preload_libraries` 并重启后启用。预览版本记录 `SELECT`、`INSERT` 和 `UPDATE` 活动。用 `pg_stat_columns_info()` 检查容量。达到 `pg_stat_columns.max` 后会跳过新列，已有条目继续累计。`pg_stat_columns_all` 向 `pg_read_all_stats` 开放。
