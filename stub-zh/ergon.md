## 用法

来源：

- [ergon-v0.1.0](https://github.com/matroidbe/pg_extensions-releases/releases/tag/ergon-v0.1.0)
- [ergon-0.1.0-pg18-darwin-arm64.tar.gz](https://github.com/matroidbe/pg_extensions-releases/releases/download/ergon-v0.1.0/ergon-0.1.0-pg18-darwin-arm64.tar.gz)
- [SHA256SUMS](https://github.com/matroidbe/pg_extensions-releases/releases/download/ergon-v0.1.0/SHA256SUMS)
- [LICENSE-ergon](https://github.com/matroidbe/pg_extensions-releases/releases/download/ergon-v0.1.0/LICENSE-ergon)

`ergon` 将 WebAssembly 组件作为数据保存，并通过 PostgreSQL 函数调用。0.1.0 发布提供适用于 macOS arm64 和 Linux amd64 的 PostgreSQL 18 二进制包。本次发布未提供源码；本文接口依据发布校验清单、包清单和安装 SQL 核对。

### 启用

安装与实际平台匹配的包并验证校验值，再由超级用户创建扩展。它使用固定的 `ergon` schema，无需共享预加载。

```sql
CREATE EXTENSION ergon;
SELECT * FROM ergon.verify();
SELECT name, sandbox_role, fuel, mem_mb FROM ergon.function;
```

### 组件工作流

管理员将编译后的组件传给 `ergon.register_module(bytes, world, signature)`，取得内容哈希。允许的接口类型为 `compute`、`reader` 和 `writer`。在 `ergon.function` 中将哈希与受限执行角色绑定，再用 `ergon.register(schema, name, args, returns, volatility)` 创建有类型的包装函数，仅向预期调用者授予执行权限。`ergon.run(name, input)` 是管理用 JSON 接口。注册组件和修改绑定指针属于代码部署，应先审查组件及其申请的 SQL 访问。

`ergon.trust_key` 管理 Ed25519 密钥。`ergon.describe` 按指定角色检查 SQL，绑定变化会调用 `ergon.verify_binding`。安装 SQL 将每个绑定的默认燃料设为十亿单位、内存设为 256 MB。这些是绑定级限制，不能据此认定任意组件安全。过程语言不可信，管理函数默认撤销 PUBLIC 执行权限。

### 恢复与运维

组件、绑定、密钥、类型映射和调用日志表会纳入扩展配置转储。恢复时应明确还原角色和授权，并在恢复后执行 `ergon.verify()`。编译后的本机缓存位于 `$PGDATA/ergon/cwasm`，与数据库中的组件字节分开保存。`ergon.cache_cleanup()` 是管理维护接口。监控调用日志，并在更改绑定前保留已审查的旧组件哈希。

发布采用 Matroid-SAL-1.0，包含内部使用授权，其他用途另有商业条款；部署时应核对原始许可。
