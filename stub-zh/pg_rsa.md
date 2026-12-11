## 用法

来源：

- [README.md](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/README.md)
- [dist/pg_rsa.control](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/dist/pg_rsa.control)
- [LICENSE](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/LICENSE)
- [dist/sql/pg_rsa--1.0.sql](https://github.com/barrownicholas/pg_rsa/blob/0f6b9b63844ccdad38f1f1a75fc09fdd9295e700/dist/sql/pg_rsa--1.0.sql)

`pg_rsa` 1.0 使用 OpenSSL 生成消息的 RSA 签名并验证签名。上游要求 PostgreSQL 15 或更新版本。安装需要管理员权限，扩展不可迁移模式。

### 启用与检查

```sql
CREATE EXTENSION pg_rsa;
SELECT pg_rsa_test();
```

`pg_rsa_sign(message,private_key,algorithm)` 返回 `bytea`，`pg_rsa_sign_b64` 返回 base64 文本。`pg_rsa_verify(message,public_key,algorithm,signature)` 和 `pg_rsa_verify_b64` 返回布尔值。`pg_rsa_algorithms` 枚举支持 `SHA256`、`SHA384`、`SHA512`，签名默认使用 `SHA256`。签名传入 PEM 私钥，验证传入 PEM 公钥。

自检使用公开测试密钥，并非密钥生成接口。扩展提供签名功能，不提供加密或受保护的密钥存储。实际密钥应通过受控应用输入传递，避免私钥进入 SQL 日志或共享查询历史。未要求预加载，也未定义自有配置。
