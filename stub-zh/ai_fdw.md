## 用法

来源：

- [README.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/README.md)
- [extension/ai_fdw.control](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/ai_fdw.control)
- [LICENSE](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/LICENSE)
- [extension/ai_fdw--0.2.0.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/ai_fdw--0.2.0.sql)
- [extension/postgresql_openai--0.4.7.sql](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/extension/postgresql_openai--0.4.7.sql)
- [docs/compatibility.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/compatibility.md)
- [docs/security_model.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/security_model.md)
- [docs/structured_query.md](https://github.com/alexsis71/postgresql-openai-release/blob/bbd68cfcd03381b9d093792f265814f7cf85016b/docs/structured_query.md)

`ai_fdw` 0.2.0 提供 `postgresql_openai` 使用的原生传输与外部数据接口。对象位于固定的 `ai_fdw` 模式。外部表只读，采用串行扫描。

### 启用与授权

已核对的源码构建覆盖 Linux 上的 PostgreSQL 17–19。由管理员安装匹配的原生库及 SQL 文件。本扩展族依赖 `http`，必须安装 `ai_fdw.so` 和 libcurl；未要求预加载。

```sql
CREATE EXTENSION ai_fdw CASCADE;
CREATE EXTENSION postgresql_openai;
SELECT extname, extversion FROM pg_extension
WHERE extname IN ('ai_fdw', 'postgresql_openai') ORDER BY extname;
```

模型调用前需配置 FOREIGN SERVER 目标与 USER MAPPING 凭据。调用者需要服务器 USAGE、获授权的用户映射及 SQL 接口权限。密钥绑定还限制端点与允许的角色；重定向会被拒绝。

### 传输与查询边界

声明的服务器固定 `base_url`，请求参数不能替换目标。`ai_fdw.bind_secret` 将存储密钥绑定到服务器和端点。空角色允许列表不授予访问权限。个人映射认证失败不会回退到公共凭据；公共映射要求 `allow_public_mapping=true`。

模型提取结果按 Foreign Scan 节点物化。在不同节点中复用关系可能产生独立请求及不同结果。语义提取还要求配套扩展、获授权的源文档与可读写事务。事务回滚不能撤销外部调用，网络出口策略仍须由运维人员配置。
