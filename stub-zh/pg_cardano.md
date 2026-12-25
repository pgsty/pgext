## 用法

来源：

- [pg_cardano--1.3.0--1.3.1.sql](https://github.com/cardano-community/pg_cardano/blob/v1.3.1/sql/pg_cardano--1.3.0--1.3.1.sql)
- [1.3.1 发布说明](https://github.com/cardano-community/pg_cardano/releases/tag/v1.3.1)
- [1.3.1 交易解码接口](https://github.com/cardano-community/pg_cardano/blob/v1.3.1/README.md)
- [1.3.1 控制文件](https://github.com/cardano-community/pg_cardano/blob/v1.3.1/pg_cardano.control)
- [从 1.2.3 升至 1.3.0 的 SQL](https://github.com/cardano-community/pg_cardano/blob/v1.3.0/sql/pg_cardano--1.2.3--1.3.0.sql)
- [1.2.3 发布说明](https://github.com/cardano-community/pg_cardano/releases/tag/v1.2.3)
- [1.2.2 发布说明](https://github.com/cardano-community/pg_cardano/releases/tag/V1.2.2)

`pg_cardano` 1.3.1 来自 cardano-community 仓库，提供面向 Cardano 的二进制与密码学函数。本次发布记录了 PostgreSQL 15–19 与 pgrx 0.20.1 支持。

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

### 1.3.0 的交易解码器

`cardano.tx_decode(bytea [, boolean])` 解码 Byron 至 Dijkstra 各受支持时代的交易 CBOR；`cardano.tx_output(bytea,integer [, boolean])` 解码单个输出。`_text` 变体返回 JSON 文本，`cardano.tx_hash(bytea)` 计算交易编号，`cardano.tx_decode_error(bytea)` 返回解码诊断。输入格式对应 cardano-db-sync 的 `tx_cbor.bytes`，无需时代参数。原有函数保持不变。

已有数据库的扩展版本为 1.2.3 时，先安装 1.3.0 文件，再通过随包升级脚本注册解码函数。输出索引越界时返回 NULL。需要检查交易字节且不中断查询时，可用 `cardano.tx_decode_error`，输入有效时返回 NULL。

```sql
ALTER EXTENSION pg_cardano UPDATE TO '1.3.0';
```

### 升级到 1.3.1

此版本修复上游 Linux 预编译包的加载问题。安装匹配的文件后，在 1.3.0 上执行 `ALTER EXTENSION pg_cardano UPDATE TO '1.3.1'`。上游提供的 SQL 脚本为空，只更新版本记录，保留现有对象定义。
