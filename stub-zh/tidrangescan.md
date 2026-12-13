## 用法

来源：

- [README.md](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/README.md)
- [tidrangescan.control](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/tidrangescan.control)
- [tidrangescan--1.0.sql](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/tidrangescan--1.0.sql)
- [tidrangescan.cpp](https://github.com/opengauss-mirror/Plugin/blob/cb21dc2b694f30908f8f9399cef4727cbef0f456/contrib/tidrangescan/tidrangescan.cpp)

`tidrangescan` 1.0 为 openGauss 增加自定义扫描方式，处理表的 `ctid` 系统列上的不等式条件。它依赖 openGauss 可扩展算子接口；本条目不声明支持上游 PostgreSQL。

### 启用并检查计划

安装匹配的内核与模块文件，由特权运维角色创建扩展。在现有 `shared_preload_libraries` 列表中加入 `tidrangescan`，保留其他条目，然后重启数据库服务器。

```sql
CREATE EXTENSION tidrangescan;
CREATE TABLE tid_demo(id integer);
INSERT INTO tid_demo SELECT generate_series(1,10000);
EXPLAIN (COSTS OFF)
SELECT * FROM tid_demo WHERE ctid >= '(10,0)'::tid;
```

上游示例使用该条件选择第 10 页及后续页面中的元组。通过 EXPLAIN 检查是否使用 Tid Range Scan 及其 TID 条件；扫描资格和优化器成本仍会影响路径选择。安装 SQL 提供模块入口 `pg_catalog.tidrangescan_invoke()`。

### 边界

物理元组地址不是稳定的应用标识。更新和表重写都可能改变地址，不能将保存的 TID 范围作为持久分页或迁移检查点。应在实际 openGauss 版本和表布局上，将计划与结果集同普通扫描比较。

升级时保持库与 SQL 文件匹配，重启使用预加载模块的会话，并重新检查计划。实现保留 PostgreSQL 许可证声明。
