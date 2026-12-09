## 用法

来源：

- [README.md](https://github.com/thefoxbyte/foxbyte/blob/4ef492f3a13fef26e137370e10136041acc21e55/README.md)
- [bb_identity.control](https://github.com/thefoxbyte/foxbyte/blob/4ef492f3a13fef26e137370e10136041acc21e55/docker/postgres/bb_identity/bb_identity.control)
- [bb_identity--0.3.sql](https://github.com/thefoxbyte/foxbyte/blob/4ef492f3a13fef26e137370e10136041acc21e55/docker/postgres/bb_identity/bb_identity--0.3.sql)
- [Makefile](https://github.com/thefoxbyte/foxbyte/blob/4ef492f3a13fef26e137370e10136041acc21e55/docker/postgres/bb_identity/Makefile)
- [Dockerfile](https://github.com/thefoxbyte/foxbyte/blob/4ef492f3a13fef26e137370e10136041acc21e55/docker/postgres/Dockerfile)
- [LICENSE](https://github.com/thefoxbyte/foxbyte/blob/4ef492f3a13fef26e137370e10136041acc21e55/LICENSE)

为 Foxbyte PostgreSQL 提供 Ed25519 验证及身份基础功能。

### 启用与使用

```sql
CREATE EXTENSION bb_identity;
SELECT bbid_txn_id();
```

使用 Foxbyte 的 PostgreSQL 18 构建。模块提供 `bbid_ed25519_verify`，以及 Foxbyte 应用身份层所用的事务标识函数。保留 `bbid_mask_hmac` 的受限权限。该扩展是 Foxbyte 的组件。
