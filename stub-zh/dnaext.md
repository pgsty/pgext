## 用法

来源：

- [README.md](https://github.com/raybaz2003/database-dna-sequencing/blob/60a11e149448020af079b074d1ce28925a52798e/README.md)
- [dnaext.control](https://github.com/raybaz2003/database-dna-sequencing/blob/60a11e149448020af079b074d1ce28925a52798e/src/dnaext.control)
- [dnaext--1.0.sql](https://github.com/raybaz2003/database-dna-sequencing/blob/60a11e149448020af079b074d1ce28925a52798e/src/dnaext--1.0.sql)
- [dnaext.c](https://github.com/raybaz2003/database-dna-sequencing/blob/60a11e149448020af079b074d1ce28925a52798e/src/dnaext.c)

`dnaext` 1.0 是用于紧凑 DNA 序列与 k-mer 分析的学术 C 扩展。所核对源码记录了 PostgreSQL 16 和 17 支持。安装需要超级用户，无需预加载或重启；该源码修订中未找到明确的许可授权。

### 存储与查询序列

```sql
CREATE EXTENSION dnaext;
CREATE TABLE reads (id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, dna_seq dna);
INSERT INTO reads (dna_seq) VALUES ('ACGTACGT'), ('GTCAGTCA');
SELECT r.id, k.value
FROM reads r, generate_kmers(r.dna_seq, 4) AS k(value)
WHERE 'ANGT'::qkmer @> k.value;

CREATE TABLE kmers (value kmer);
INSERT INTO kmers SELECT generate_kmers(dna_seq, 4) FROM reads;
CREATE INDEX kmers_prefix_idx ON kmers USING spgist (value kmer_spgist_ops);
SELECT * FROM kmers WHERE value ^@ 'ACG'::kmer;
SELECT value, count(*) FROM kmers GROUP BY value;
```

`dna` 和 `kmer` 接受不区分大小写的 A、C、G、T，拒绝其他碱基；`qkmer` 接受 IUPAC 歧义符号，包括表示任意碱基的 N。`generate_kmers(dna, k)` 按步长一返回滑动窗口，`length` 返回三种类型的碱基数。

### 运算符与限制

`kmer` 的相等比较与哈希支持 GROUP BY、DISTINCT、哈希连接及哈希索引。`kmer_spgist_ops` 操作符类加速相等查询和 `^@` 前缀查询。模式运算符 `qkmer @> kmer` 检查歧义匹配，但不是额外的 SP-GiST 策略。k-mer 不支持 B-tree 排序或 ORDER BY。

两种短序列类型最多容纳 32 个碱基。`dna` 使用 16 位长度字段，上限为 65,535 个碱基，但值不压缩也不外置存储，整行必须放入一个数据库页；在 8 kB 页上，单列实际约可容纳 30,000 个碱基。长基因组应拆成读段或片段。

### 服务端 FASTQ 加载

`load_fastq_data(filename, maximum_insertions, table_to_be_filled)` 读取 PostgreSQL 服务器上的文件，将接受的读段插入目标表的 `dna_seq` 列，跳过含未知碱基的读段。服务器进程必须能够读取路径。PUBLIC 执行权限已撤销，实现还会检查超级用户身份；这不是客户端文件上传接口。
