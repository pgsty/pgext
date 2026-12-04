## 用法

来源：


- [README.md](https://github.com/christianyousef164/pg-genomics/blob/f2764b250f8a4908a2420c621071fb4307a68fea/README.md)
- [genomics.control](https://github.com/christianyousef164/pg-genomics/blob/f2764b250f8a4908a2420c621071fb4307a68fea/genomics.control)
- [genomics--0.1.sql](https://github.com/christianyousef164/pg-genomics/blob/f2764b250f8a4908a2420c621071fb4307a68fea/genomics--0.1.sql)
- [Makefile](https://github.com/christianyousef164/pg-genomics/blob/f2764b250f8a4908a2420c621071fb4307a68fea/Makefile)

`genomics` 0.1 是 `pg-genomics` 项目的扩展名，提供基因组区间、压缩 DNA 与基因型值、聚合函数和操作符类。官方文档列出的服务器版本为 PostgreSQL 16。原生扩展由超级用户安装，可迁移模式，无需共享预加载。

### 类型与核心查询

```sql
CREATE EXTENSION genomics;
SELECT '1:100-200'::genomic_region && '1:150-250'::genomic_region;
SELECT length('1:1-7 GATTACA'::dna);
SELECT substr('1:1-7 GATTACA'::dna, '1:2-4'::genomic_region);
SELECT counts('1:1-10 00100001?0'::genotype);
```

`genomic_region` 表示染色体及两端均包含的区间。`dna` 将区间与序列组合，示例子串为 `1:2-4 ATT`。`genotype` 编码 0、1、2 及未知突变状态，`counts` 按此顺序返回计数，因此示例结果为 `{7,2,0,1}`。

### 聚合与索引

```sql
SELECT reference(seq)
FROM (VALUES ('1:1-4 ACGN'::dna), ('1:1-4 AGGN'::dna)) AS samples(seq);

SELECT genetic_distance(a, b)
FROM (VALUES ('1:1-10 0000000010'::genotype,
              '1:1-10 00100001?0'::genotype)) AS samples(a, b);
```

`reference` 通过逐位置投票构造参考序列，`genetic_distance` 聚合成对基因型的比较。提供的 GIN 操作符类用于加速基因型突变模式检索，B-tree 类支持区间相等与字典序比较。存在重叠操作符 `&&` 并不表示 B-tree 能加速任意重叠检索。

### 数据与运行边界

使用文档规定的坐标和序列格式，导入实际数据前校验区间长度。项目使用 PostgreSQL TOAST，并依赖常规表与索引维护。外部评估数据集未随项目附带，基准结果不能代表其他负载的性能。所审阅源码修订中未找到许可证授权。
