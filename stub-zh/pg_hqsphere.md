## 用法

来源：

- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/pg_hqsphere/README.md)
- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/pg_hqsphere/pg_hqsphere.control)
- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/pg_hqsphere/pg_hqsphere--0.1.0.sql)
- [Official source](https://github.com/ANYCRUDE/pg_hqsphere/blob/v0.2.0/LICENSE)

`pg_hqsphere` 通过 Rust 引擎与 C 接口提供汉明距离索引、二进制指纹和媒体检查。发行版 0.2.0 仍使用扩展 SQL/控制版本 `0.1.0`。支持 PostgreSQL 14–18，使用原生共享库，需要超级用户安装。首次安装没有要求预加载或重启服务器。

### 汉明距离搜索

```sql
CREATE EXTENSION pg_hqsphere;
CREATE TABLE media_hashes (id bigint PRIMARY KEY, hash bigint NOT NULL);
CREATE INDEX media_hashes_mih ON media_hashes
    USING gin (hq_mih_tokens(hash) hq_mih_gin_ops);
SELECT id, hq_hamming(hash, 1234567890123456789) AS distance
FROM media_hashes
WHERE hq_mih_tokens(hash) &? hq_mih_probes(1234567890123456789, 7)
  AND hq_hamming(hash, 1234567890123456789) <= 7
ORDER BY distance;
```

`hq_mih_tokens` 与 `hq_mih_probes` 为 GIN 运算符类生成候选项。必须保留精确的 `hq_hamming` 条件，排除超出指定半径的候选项。探测半径限于 0–15，半径越大，需要检查的候选项通常越多。`hq_simhash(text)` 生成 64 位文本哈希。

### 指纹与检查

```sql
SELECT hq_fingerprint(convert_to('example', 'UTF8'));
SELECT * FROM hq_scan(convert_to('example', 'UTF8'));
```

`hq_fingerprint` 返回 56 字节指纹，可选的并行模式使用 Rust 工作线程。`hq_d_full`、`hq_d_inv`、`hq_delta_theta` 与 `hq_energies` 提供结构比较和分量信息。这些相似性指纹不是密码学完整性证明。

`hq_scan_media` 针对支持的 PNG、WebP、BMP、WAV 和 JPEG 输入，报告格式、尺寸、尾随字节及空间域/PCM 最低有效位指标。有损 JPEG/VP8 的 DCT 隐写不在这类空间域分析的覆盖范围内。指标只应作为检查线索，不能保证内容无害或恶意；调用方需处理格式错误和不支持的输入。

### 运维

索引采用 PostgreSQL 常规的 GIN 维护、WAL 与 MVCC 机制。扩展不运行后台服务，也不提供应用数据。原生共享库与带版本的 SQL 文件应来自同一发行版；发行标签本身不代表存在新的 SQL 升级路径。项目提供 AGPL 许可和单独的商业许可。
