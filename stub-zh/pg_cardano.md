## 用法

来源：

- [README.md](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/README.md)
- [Cargo.toml](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/Cargo.toml)
- [pg_cardano.control](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/pg_cardano.control)
- [LICENSE](https://github.com/Fell-x27/pg_cardano/blob/26333429cb1f81ec827f61a451c43889084f9544/LICENSE)

`pg_cardano` 提供面向 Cardano 的二进制与密码学函数。所核对的原始仓库仍声明版本 1.2.0，现记录了 PostgreSQL 15–19 与 pgrx 0.20.1 支持。社区分支的 1.2.1 发布属于另一来源，不改变此修订的版本。

### 核心用法

安装需要超级用户，扩展不可迁移，无需预加载。函数位于 `cardano` 模式。

```sql
CREATE EXTENSION pg_cardano;
SELECT cardano.base58_encode('Cardano'::bytea);
SELECT cardano.base58_decode('3Z6ioYHE3x');
SELECT cardano.bech32_encode('ada', 'is amazing'::bytea);
SELECT cardano.blake2b_hash('Cardano is amazing!'::bytea, 32);
SELECT cardano.cbor_decode_jsonb('\xa1616101'::bytea);
SELECT cardano.cbor_encode_jsonb('{"a": 1}'::jsonb);
```

### 函数与边界

API 涵盖 Base58 与 Bech32 编解码、CBOR 与 JSONB 转换、Blake2b 哈希、Ed25519 签名与验证、CIP-105/CIP-129 dRep 辅助函数、Shelley 地址构建与解析、资产名转换及 CIP-88 验证。

简单 CBOR 转换对部分结构有意采用有损表示。需要保留结构时，应按文档的带类型 JSON 表示使用 `cardano.cbor_decode_jsonb_ext` 和 `cardano.cbor_encode_jsonb_ext`。密码学函数不提供密钥存储或访问控制，应另行限制敏感输入与应用权限。

二进制必须匹配 PostgreSQL 主版本与 CPU 架构。更新已有数据库前须检查实际安装的 SQL 升级路径，两个分支的源码版本相同，并不证明其安装文件可以互换。
