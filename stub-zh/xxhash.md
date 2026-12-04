## 用法

来源：


- [README.md](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/README.md)
- [xxhash.control](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash.control)
- [xxhash--0.1.0.sql](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash--0.1.0.sql)
- [xxhash--0.0.1--0.0.2.sql](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash--0.0.1--0.0.2.sql)
- [xxhash--0.0.2--0.1.0.sql](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/xxhash--0.0.2--0.1.0.sql)
- [CHANGELOG.md](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/CHANGELOG.md)
- [LICENSE](https://github.com/hatarist/pg_xxhash/blob/9bd7b1fb095c5af7f9748e49a937de4deb3763e4/LICENSE)

本文对应上游源码版本 0.1.0；本次复核未找到已发布的 0.1.0 发行版，目录中的现有包仍为 0.0.1。扩展支持 PostgreSQL 14–19，可重定位，需要超级用户启用，无需预加载或重启。

```sql
CREATE EXTENSION xxhash;
SELECT xxh32('https://example.com'::text);
SELECT xxh3_64('foo'::text, 42);
SELECT encode(xxh3_64b(decode('00ff10', 'hex')), 'hex');
SELECT xxh3_128_secret('foo'::text, repeat('s', 136)::bytea);
```

### 函数与表示

四种变体为 `xxh32`、`xxh64`、`xxh3_64` 和 `xxh3_128`，`xxh128` 是最后一种的别名。每种函数均接受文本或 `bytea`，并可附带 bigint 种子。文本按服务器编码的字节进行哈希；`bytea` 保留任意二进制输入，包括 NUL 字节。不传种子时使用 0。

不带 `b` 后缀的名称分别返回 8、16、16 或 32 个字符的小写十六进制文本。`xxh32b`、`xxh64b`、`xxh3_64b`、`xxh3_128b` 及别名 `xxh128b` 返回规范大端表示的 `bytea`。所有函数均具有不可变、严格和并行安全属性。

XXH32 种子范围为 0–4294967295。其他变体接受任意 bigint，负值按 64 位补码种子解释。`xxh3_64_secret`、`xxh3_64b_secret`、`xxh3_128_secret` 和 `xxh3_128b_secret` 接受调用者提供的至少 136 字节的秘密数据，与基于种子的哈希方式独立。过短的秘密数据或越界的 XXH32 种子会报错。

### 升级与限制

安装 0.1.0 共享库与 SQL 文件后，附带的升级链可从 0.0.1 经 0.0.2 升至 0.1.0。本源码版本修复了每次调用产生的内存泄漏，以及大端系统上非规范的 128 位二进制输出。从受影响版本升级时，应检查已存储的哈希值及依赖索引。它还移除了捆绑的 GPL 辅助头文件；扩展代码仍为 MIT，捆绑的 xxHash 库为 BSD-2-Clause。

```sql
ALTER EXTENSION xxhash UPDATE TO '0.1.0';
```

xxHash 是非加密哈希。种子和秘密数据并不能使其适用于密码存储、签名或需要抵抗攻击的完整性校验。
