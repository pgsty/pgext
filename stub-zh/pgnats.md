## 用法

来源：

- [sql/pgnats--1.1.1--2.0.0.sql](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/sql/pgnats--1.1.1--2.0.0.sql)

- [上游 README](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/README.md)
- [安装指南](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/INSTALL.md)
- [扩展 control 文件](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/pgnats.control)
- [扩展 Cargo 清单](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/Cargo.toml)
- [1.1.0 版本升级 SQL](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/sql/pgnats--1.0.0--1.1.0.sql)

- [1.1.1 changelog](https://github.com/luxms/pgnats/blob/b3f88e335fad2210c26e280e0d341c968f4d5b76/CHANGELOG.md)

`pgnats` 通过 SQL 函数连接 NATS 服务器，提供发布或请求消息、JetStream、键值存储、对象存储和可选主题订阅。使用 `nats_subscribe` 与 `nats_unsubscribe` 的后台工作进程功能时明确要求预加载：

```ini
shared_preload_libraries = 'pgnats.so'
```

重启 PostgreSQL，创建扩展及数据库中唯一允许的 NATS 外部服务器，再调用消息 API：

```sql
CREATE EXTENSION pgnats;

CREATE SERVER nats_fdw_server
  FOREIGN DATA WRAPPER pgnats_fdw
  OPTIONS (host 'nats.example.net', port '4222', capacity '128');

SELECT nats_publish_jsonb(
  'events.order.created',
  '{"id":42}'::jsonb
);

SELECT nats_request_text('service.echo', 'ping', 1000);
```

### 兼容性与权限

2.0.0 支持 PostgreSQL15–18；PostgreSQL14 需使用旧版本。SQL API 未改变。订阅回调接收一个 bytea 参数；订阅、键值和对象存储函数取决于构建特性。应限制 EXECUTE 与 NATS 侧 ACL，并按需配置 TLS。每个数据库只允许一个 pgnats_fdw 服务器。

### 升级至 2.0.0

此版本使用 Luxms 的 pgrx0.20.1 分支并更新涉及安全的依赖。安装与 PostgreSQL 大版本匹配的二进制后重启，以替换已加载的库和订阅工作进程。发布物包含明确的1.1.1至2.0.0 SQL 升级：

```sql
ALTER EXTENSION pgnats UPDATE TO '2.0.0';
```
