## 用法

来源：

- [pgck--0.6.4--0.6.5.sql](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/src/sql/pgck--0.6.4--0.6.5.sql)
- [README.md](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/README.md)
- [src/pgck.control](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/src/pgck.control)
- [src/Cargo.toml](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/src/Cargo.toml)
- [CHANGELOG.md](https://github.com/styk-tv/pgCK/blob/684cc1852b9306339d02a7cfd90d618bd91bc098/CHANGELOG.md)
- [src/sql/pgck--0.6.1--0.6.2.sql](https://github.com/styk-tv/pgCK/blob/9c2bbf09a579135b52c8aabecb792bd545cb546c/src/sql/pgck--0.6.1--0.6.2.sql)

`pgck` 在 PostgreSQL 18 上处理 RDF 数据和 SHACL 校验，可通过 NATS 接收请求。公开接口 `ckp.dispatch` 接受操作名和 JSON 载荷。

### 启用与检查

在服务器上安装 `pgrdf` 和 `pgcrypto` 的扩展文件。将 `pgck` 追加到现有的 `shared_preload_libraries` 列表并重启，以启用共享运行时。超级用户可在目标库安装扩展并核对 SQL 版本。

```sql
CREATE EXTENSION pgck CASCADE;
SELECT extversion FROM pg_extension WHERE extname = 'pgck';
```

PostgreSQL 18 发行包提供普通构建和 `-nats` 构建。应用应使用后者，配置身份后通过 NATS-WSS 调用。以 `ck_participant` 身份直接调用 SQL 仅用于调试。0.6.0 的 `surface.check` 默认跳过各内核的存储用量统计，传入 `{"perKernel": true}` 可包含这些数据。

### 0.6.2 的模块审批

内核要求审批时，通过 `kernel.propose_change` 提交 `adopt_module` 或 `drop_module`。直接变更可能返回 `needs_agreement`。如果模块在提案提交后发生变化，`module_changed` 表示提案中的版本没有生效。

### 0.6.5 中声明的适用范围

调用 `decision.record` 时传入 `places` 列表，将声明关联到函数、文件或命令。客户端可以在提出修改前检查 `function:ckp.dispatch` 上已有的声明。
