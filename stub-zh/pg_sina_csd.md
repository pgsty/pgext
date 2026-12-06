## 用法

来源：

- [README.md](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/README.md)
- [pg_sina_csd.control](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/pg_sina_csd.control)
- [pg_sina_csd--0.2.sql](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/sql/pg_sina_csd--0.2.sql)
- [pg_sina_csd--0.2--0.3.sql](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/sql/pg_sina_csd--0.2--0.3.sql)
- [CMakeLists.txt](https://github.com/zzbaw130/femu-csd-docker/blob/aef85ec690b9567c12fb246d4cffcbc18b668296/code/apps/pg_sina_csd/CMakeLists.txt)

`pg_sina_csd` 0.3 是 SQLerate 研究扩展，在 SNIA/FEMU 计算存储上执行 PostgreSQL 12 只读查询。它需要项目设备程序、SNIA 库、NVMe 权限和预先准备的冻结 Heap 镜像，并非可写数据库的通用加速器；已检查的扩展目录没有可单独核实的许可证授权。

### 准备实验关系

先安装匹配的扩展与设备组件，再由超级用户创建扩展，为已冻结且不可变的实验表建立映射。固定模式为 `sina_csd`。0.3 安装通过提供的 0.2 基础脚本及 0.2 至 0.3 升级脚本完成，后者使用 PL/pgSQL。

```sql
CREATE EXTENSION pg_sina_csd;
SELECT sina_csd.version();
SELECT sina_csd.prepare('public.lineitem'::regclass);
LOAD 'pg_sina_csd';
SET pg_sina_csd.exe_path = 'SQLerate';
EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF)
SELECT count(*) FROM public.lineitem;
```

表必须先满足全部可见、已冻结镜像的要求。`sina_csd.prepare` 检查 Heap/索引文件、关系标识和 FIEMAP 区段，将映射写入 `sina_csd.relations`、`sina_csd.columns`、`sina_csd.indexes` 与 `sina_csd.extents`。重启 FEMU、重新加载数据库文件、重建索引或改变文件布局后，必须重新准备，不能继续使用旧映射。

### 执行模式

`pg_sina_csd.exe_path` 可选 `host-only`、`filter-only`、`csd-without-hpcp`、`csd-with-hpcp` 或 `SQLerate`。第一种保持原生执行，其他模式逐步卸载支持的工作；不支持的计划回退 PostgreSQL。专项 `ibex` 模式利用已准备的整数前导键 B-tree 映射处理受限聚合负载，`sina_csd.prepare_ibex` 生成分组边界。标出的 `auto` 模式尚未实现。

`pg_sina_csd.hpcp` 控制主机文件页缓存填充，默认开启；`pg_sina_csd.dcp` 控制 PostgreSQL 缓冲填充，默认关闭。HPCP 需要项目的 Guest 内核模块和设备权限，两条路径都限定于冻结只读镜像。`pg_sina_csd.profile` 提供计时和计数信息；缓存填充尽力而为，不保证加速当前查询。

### 会话与安全边界

`LOAD` 初始化连接级 SNIA 资源。如需自动加载，在保留已有 `session_preload_libraries` 条目的基础上加入本库并重新连接。不能放入 `shared_preload_libraries`，因为上游设计需要避免设备连接和线程随 fork 继承。应在文档规定的隔离环境中准备与测试，保持映射数据不可变，并与原生 `host-only` 模式核对结果，再解释性能测量。
