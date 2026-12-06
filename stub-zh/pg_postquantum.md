## 用法

来源：

- [README.md](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/README.md)
- [LICENSE](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/LICENSE)
- [pg_postquantum.control](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_postquantum/pg_postquantum.control)
- [pg_postquantum--1.0.sql](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_postquantum/pg_postquantum--1.0.sql)
- [pg_postquantum.c](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_postquantum/pg_postquantum.c)
- [meson.build](https://github.com/Vern-AllWorks-LLC/alohadb/blob/44df2778b344d6a24d5350a9cee6daa66f832a97/contrib/pg_postquantum/meson.build)

`pg_postquantum` 1.0 在基于 PostgreSQL 18 的 AlohaDB 21.10.0 中提供 ML-KEM 封装、ML-DSA 签名和公钥加密。密码学实现要求 OpenSSL 3.5 或更新版本，尚未证实可直接移植到原版 PostgreSQL。

### 启用与加密

扩展受信任且允许迁移模式：服务器文件安装后，具有数据库 CREATE 权限的角色即可创建扩展，无需预加载或重启。

```sql
CREATE EXTENSION pg_postquantum;
SELECT pq_available();
WITH keys AS MATERIALIZED (
    SELECT * FROM pq_kem_keypair()
), encrypted AS MATERIALIZED (
    SELECT private_key, pq_encrypt('example message'::text, public_key) AS envelope
    FROM keys
)
SELECT pq_decrypt_text(envelope, private_key) FROM encrypted;
```

示例只在单条语句中保留临时密钥。实际私钥应另行保护，避免出现在 SQL 日志或可被广泛读取的表中。功能是否可用取决于服务器 OpenSSL 提供的算法，不能仅由扩展安装成功判断。

### 函数索引

- `pq_kem_keypair`、`pq_kem_encapsulate` 和 `pq_kem_decapsulate` 创建密钥并协商共享密钥。默认算法为 `X25519-ML-KEM-768`；原始 KEM 还支持 `ML-KEM-512`、`ML-KEM-768` 和 `ML-KEM-1024`。
- `pq_sign_keypair`、`pq_sign` 和 `pq_verify` 创建与验证签名。默认算法为 `ML-DSA-65`，另可选择 `ML-DSA-44` 和 `ML-DSA-87`。
- `pq_public_key` 根据私钥及显式指定的算法导出公钥。
- `pq_encrypt`、`pq_decrypt` 和 `pq_decrypt_text` 将密钥封装与 AES-256-GCM 结合。加密封装支持默认混合算法及 ML-KEM-768/1024，并非所有原始 KEM 选项都可用于此接口。

通信两端须使用相同算法与密钥编码。密钥使用原始编码，混合密钥按顺序拼接 ML-KEM 与 X25519 部分。文本函数使用 UTF-8，二进制函数使用 bytea。

### 维护与安全边界

`PQE1` 封装包含算法标识、KEM 密文、随机数、加密数据及认证标签。迁移数据或备份时，应保留兼容的解密程序和密钥。安装扩展并不提供密钥生命周期管理、授权、协议身份认证或应用合规认证。

保持 AlohaDB 扩展与 OpenSSL 库匹配。将持久数据交给此预览模块前，应使用实际部署版本验证加解密往返、篡改输入与恢复流程。
