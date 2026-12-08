## 用法

来源：

- [README.md](https://github.com/dimitri/tapoueh.org/blob/c24c8ab3cc5a20d914bd44908102998cffad4331/content/post/2026/11/distributed-primary-keys/extension/README.md)
- [regionseq.control](https://github.com/dimitri/tapoueh.org/blob/c24c8ab3cc5a20d914bd44908102998cffad4331/content/post/2026/11/distributed-primary-keys/extension/regionseq.control)
- [regionseq--1.0.sql](https://github.com/dimitri/tapoueh.org/blob/c24c8ab3cc5a20d914bd44908102998cffad4331/content/post/2026/11/distributed-primary-keys/extension/regionseq--1.0.sql)
- [Makefile](https://github.com/dimitri/tapoueh.org/blob/c24c8ab3cc5a20d914bd44908102998cffad4331/content/post/2026/11/distributed-primary-keys/extension/Makefile)

`regionseq` 1.0 是在多个区域生成 `bigint` 主键的序列访问方法。源码需要 PostgreSQL 序列访问方法补丁的第 29 版或更新版本，适用于打过补丁的服务器。

### 分配主键

安装匹配的模块，由管理员将 `regionseq` 加入 `shared_preload_libraries`。为每个区域设置不同的 `regionseq.region_id`，同一区域的备库沿用主库的值。重启后创建扩展。缺少区域 ID 时，主键分配会失败。

```sql
CREATE EXTENSION regionseq;
SET default_sequence_access_method = 'regionseq';
CREATE SEQUENCE orders_id_seq AS bigint;
SELECT nextval('orders_id_seq');
```

主键编码了时间、区域、时间线和计数器。使用 `regionseq_region` 和 `regionseq_time` 解码。此访问方法支持持久序列和临时序列，`INCREMENT` 与 `CACHE` 均为 1。依赖跨区域主键唯一性前，先规划备库隔离，并核对上游所述的时钟回拨和故障切换边界。
