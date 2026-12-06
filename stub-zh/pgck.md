## 用法

来源：

- [项目说明](https://github.com/styk-tv/pgCK/blob/075c5aa8c5378504d4af78af810445c5d7a0107d/README.md)
- [扩展控制文件](https://github.com/styk-tv/pgCK/blob/075c5aa8c5378504d4af78af810445c5d7a0107d/pgck.control)
- [构建清单](https://github.com/styk-tv/pgCK/blob/075c5aa8c5378504d4af78af810445c5d7a0107d/Cargo.toml)

`pgck` 在 PostgreSQL 18 上处理 RDF 数据和 SHACL 校验，可通过 NATS 接收请求。公开接口 `ckp.dispatch` 接受操作名和 JSON 载荷。

### 启用与检查

在服务器上安装 `pgrdf` 和 `pgcrypto` 的扩展文件。将 `pgck` 追加到现有的 `shared_preload_libraries` 列表并重启，以启用共享运行时。超级用户可在目标库安装扩展并核对 SQL 版本。

```sql
CREATE EXTENSION pgck CASCADE;
SELECT extversion FROM pg_extension WHERE extname = 'pgck';
```

上游分别发布普通构建和带 NATS 的构建。部署 NATS 客户端时选择带 NATS 的构建，并配置与实例对应的身份。`instance.validate` 可校验载荷，写入操作还需要已声明的身份及相应授权。
