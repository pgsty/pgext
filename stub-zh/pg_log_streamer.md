## 用法

来源：

- [README.md](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/README.md)
- [pg_log_streamer/pg_log_streamer.control](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/pg_log_streamer/pg_log_streamer.control)
- [pg_log_streamer/Cargo.toml](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/pg_log_streamer/Cargo.toml)
- [pg_log_streamer/src/lib.rs](https://github.com/pgexperts/pg_log_streamer/blob/f934d9b3860cc609fcfbb13f1bfdebde183e54d7/pg_log_streamer/src/lib.rs)

`pg_log_streamer` 1.0.0 在 PostgreSQL 14–18 上通过共享环形缓冲区和 QUIC 后台工作进程转发服务器日志。启动 `pg_log_receiver` 时应使用与接收端 IP 地址匹配的证书。将以下设置加入 `postgresql.conf` 时保留原有预加载项。

```ini
shared_preload_libraries = 'pg_log_streamer'
pg_log_streamer.server_addr = '127.0.0.1:4433'
pg_log_streamer.min_severity = 8
```

重启服务器以启动工作进程。接收地址必须使用 IP 地址和端口。级别 8 表示从 WARNING 开始转发。使用私有 CA 时，将 `pg_log_streamer.tls_ca_path` 指向其 PEM 证书包。以超级用户在监控数据库中安装统计函数。

```sql
CREATE EXTENSION pg_log_streamer;
SELECT * FROM pg_log_streamer_stats();
```

仅在数据库注册 SQL 对象无法启动工作进程。缓冲区满或接收端不可用时可能丢弃消息。应监控丢弃量、限制接收端访问，并保留本地日志。
