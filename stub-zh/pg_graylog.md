## 用法

来源：

- [README.md](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/README.md)
- [pg_graylog.control](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/pg_graylog.control)
- [LICENSE](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/LICENSE)
- [Cargo.toml](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/Cargo.toml)
- [src/lib.rs](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/src/lib.rs)
- [src/gelf_msg.rs](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/src/gelf_msg.rs)
- [src/worker.rs](https://github.com/mfufurin/pg_graylog/blob/e700b90e914152baeadea074546f95d25867ad92/src/worker.rs)

`pg_graylog` 将应用消息按 GELF 1.1 格式发送到 Kafka 主题。需让 Graylog 消费该主题。这个 PostgreSQL 17 模块会注册共享队列和后台工作进程。

### 配置服务器

安装动态库和 pgrx 生成的 SQL 文件。将 `pg_graylog` 追加到 `shared_preload_libraries`，保留已有条目。用 `pg_graylog.kafka_address` 指定代理服务器地址，用 `pg_graylog.kafka_topic` 指定目标主题。重启 PostgreSQL 后，以超级用户身份在目标数据库执行以下语句。

```sql
CREATE EXTENSION pg_graylog;
SELECT log_to_graylog(create_gelf_template_jsonb(
  'Inventory refreshed', NULL, 'INFO',
  jsonb_build_object('service', 'inventory')));
SELECT pushed, delivered_ok, delivered_err, dropped, spool_io_errors
FROM pg_graylog_stats();
```

### 检查投递结果

启用工作进程后，消息入队并不能保证成功投递。通过 `pg_graylog_stats()` 检查投递失败、丢弃和磁盘暂存错误。`log_to_graylog_batch(text[])` 会跳过空元素，返回已接受的消息数。

模板会加入用户和数据库信息。应限制发送权限，避免记录敏感凭据，并在 Kafka 不可用时监控暂存区剩余磁盘空间。
