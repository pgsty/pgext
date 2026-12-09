## 用法

来源：

- [README.md](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/README.md)
- [Cargo.toml](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/lib/Cargo.toml)
- [lib.rs](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/lib/src/lib.rs)
- [deploy-pg-oauth-to-cloudnativepg.md](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/docs/deploy-pg-oauth-to-cloudnativepg.md)
- [LICENSE](https://github.com/jalet/pgoauth/blob/eab42c9c563c99a401902b03dfdb603131664094/LICENSE)

`pg_oauth` 为 PostgreSQL 18 连接验证 OIDC Bearer 令牌。

### 启用与使用

将验证库安装到 PostgreSQL 可搜索的位置，也可采用上游文档中的 CloudNativePG 1.29 镜像卷。配置服务端的 `oauth_validator_libraries` 和 `pg_hba.conf` 中对应的 OAuth 条目。让期望的签发者、受众和 scope 与身份提供商一致。使用 `delegate_ident_mapping=1` 时，验证器依据配置的声明判断可登录的角色。
