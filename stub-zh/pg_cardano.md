## 用法

来源：

- [1.2.3 Release](https://github.com/cardano-community/pg_cardano/releases/tag/v1.2.3)
- [Control](https://github.com/cardano-community/pg_cardano/blob/v1.2.3/pg_cardano.control)
- [Upgrade SQL](https://github.com/cardano-community/pg_cardano/blob/v1.2.3/sql/pg_cardano--1.2.2--1.2.3.sql)
- [1.2.2 release](https://github.com/cardano-community/pg_cardano/releases/tag/V1.2.2)
- [README.md](https://github.com/cardano-community/pg_cardano/blob/8cec35778d439baaf6cc285d782db9b70dbf030d/README.md)
- [Cargo.toml](https://github.com/cardano-community/pg_cardano/blob/8cec35778d439baaf6cc285d782db9b70dbf030d/Cargo.toml)
- [pg_cardano.control](https://github.com/cardano-community/pg_cardano/blob/8cec35778d439baaf6cc285d782db9b70dbf030d/pg_cardano.control)
- [LICENSE](https://github.com/cardano-community/pg_cardano/blob/8cec35778d439baaf6cc285d782db9b70dbf030d/LICENSE)
- [pg_cardano--1.2.1--1.2.2.sql](https://github.com/cardano-community/pg_cardano/blob/8cec35778d439baaf6cc285d782db9b70dbf030d/sql/pg_cardano--1.2.1--1.2.2.sql)

`pg_cardano` 1.2.3 来自 cardano-community 仓库，提供面向 Cardano 的二进制与密码学函数。本次发布记录了 PostgreSQL 15–19 与 pgrx 0.20.1 支持。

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


### 1.2.2 验证修复

本版收紧 CIP-88 池密钥授权、池标识符、nonce、COSE 见证及签名载荷检查，并在此路径直接处理 CBOR。对过去可能被接受的畸形注册，应重新核对应用预期。安装匹配的二进制；提供的 1.2.1 到 1.2.2 SQL 迁移不改变对象定义。

```sql
ALTER EXTENSION pg_cardano UPDATE TO '1.2.2';
```

### 1.2.3 注册验证

CIP-88 池注册和签名载荷的映射现在要求整数键，仍接受未知的整数键。安装匹配的文件后，从 1.2.2 执行 `ALTER EXTENSION pg_cardano UPDATE TO '1.2.3'`。
