## 用法

来源：

- [README.md](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/README.md)
- [goldenmatch_pg.control](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/goldenmatch_pg.control)
- [Cargo.toml](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/Cargo.toml)
- [goldenmatch_pg--0.20.0.sql](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/sql/goldenmatch_pg--0.20.0.sql)
- [goldenmatch_pg--0.19.0--0.20.0.sql](https://github.com/benseverndev-oss/goldenmatch/blob/989825ff089d8e6305ee6c819f4ed53164d956d8/packages/rust/extensions/postgres/sql/goldenmatch_pg--0.19.0--0.20.0.sql)

`goldenmatch_pg` `0.20.0` 版在固定的 `goldenmatch` 模式中提供 GoldenMatch 实体解析、去重、记录匹配、分析、验证、纠正和流水线辅助函数。部分标量与图算法内核使用原生 Rust；范围更广的操作会嵌入 CPython，并调用服务器安装的 `goldenmatch` 软件包。

### 从安全标量开始

```sql
CREATE EXTENSION goldenmatch_pg;
SELECT goldenmatch.goldenmatch_score(
  'John Smith', 'Jon Smyth', 'jaro_winkler'
);
```

文档化运行环境要求 PostgreSQL 15–17、Python 3.11+，以及安装在 PostgreSQL 所链接解释器中的兼容 `goldenmatch` Python 软件包。表/作业函数会读取命名关系并创建或删除结果状态；身份/纠正 API 可以接受服务器端数据库或内存文件路径。匹配分数是启发式结果，不是身份凭证。应限制运维型及文件型函数，审计动态标识符和生成对象，固定 Rust 与 Python 依赖，并用有标签数据和人工复核验证阈值。

### 0.20.0 源码契约

已核对的项目标签 v3.23.2 中，PostgreSQL 子项目声明扩展版本 0.20.0。0.19.0 到 0.20.0 的 SQL 有意留空，这一步修复的是发布打包失败。不能用单仓项目版本替代 SQL 扩展版本。

当前表操作可通过列式 SPI 路径读取常见标量列类型，其他类型回退到 JSON。`gm_run` 将同一次引擎执行得到的黄金记录、评分对及簇一起保存。从 0.13.0 升级时，应使用随附的中间 SQL 路径，并验证实际链接的 Python 环境与已存储任务结果。
