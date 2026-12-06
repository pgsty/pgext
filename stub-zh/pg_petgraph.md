## 用法

来源：


- [README.md](https://github.com/alitrack/pg_petgraph/blob/v0.3.0/README.md)
- [Cargo.toml](https://github.com/alitrack/pg_petgraph/blob/v0.3.0/Cargo.toml)
- [pg_petgraph.control](https://github.com/alitrack/pg_petgraph/blob/v0.3.0/pg_petgraph.control)
- [src/lib.rs](https://github.com/alitrack/pg_petgraph/blob/v0.3.0/src/lib.rs)
- [.github/workflows/ci.yml](https://github.com/alitrack/pg_petgraph/blob/v0.3.0/.github/workflows/ci.yml)

`pg_petgraph` 0.3.0 通过普通 SQL 函数处理成对的边数组，提供图算法。所审阅 Cargo 特性与 CI 支持 PostgreSQL 16、17、18；README 中较旧的徽章不代表当前兼容范围。

### 从边数组计算

由超级用户创建此可迁移 Rust/pgrx 扩展，无需预加载、重启或其他扩展依赖。

```sql
CREATE EXTENSION pg_petgraph;
SELECT * FROM pagerank(
  ARRAY[1,2,3,2,4]::bigint[], ARRAY[2,3,1,4,1]::bigint[]
);
SELECT * FROM scc(ARRAY[1,2,3]::bigint[], ARRAY[2,3,1]::bigint[]);
SELECT * FROM dijkstra(ARRAY[1,1,2]::bigint[], ARRAY[2,3,3]::bigint[], 1);
SELECT is_cyclic(ARRAY[1,2]::bigint[], ARRAY[2,1]::bigint[]);
```

每条边由 `sources bigint[]` 与 `targets bigint[]` 中相同位置的值组成，输出保留原始节点标识符。从表生成数组时，两个聚合必须采用相同的确定性排序。

### 函数接口

`pagerank` 返回节点得分，默认参数为 `damping = 0.85`、`max_iter = 100`。`scc` 查找强连通分量，`connected_components` 查找弱连通分量；`betweenness`、`closeness`、`eigenvector` 计算中心性，`louvain` 返回社区标识符。`dijkstra` 从指定节点计算单位边距离；`toposort` 返回拓扑顺序，遇到环则报错；`is_cyclic` 返回布尔值。

### 输入与资源限制

图是有向、无权图，每次调用都会在内存中重新构建。两个数组长度必须相同，孤立节点无法脱离边单独表示；起始节点不存在时，`dijkstra` 会失败。所审阅实现将数组内的空元素转换为节点 0，而非拒绝，因此聚合前应过滤空端点。输入规模与迭代参数需自行限制；该扩展不提供持久图存储、增量索引或磁盘遍历。
