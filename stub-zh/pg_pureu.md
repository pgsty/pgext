## 用法

来源：

- [README.md](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/README.md)
- [pg_pure.control](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure.control)
- [pg_pureu.control](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pureu.control)
- [pg_pure--0.1.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure--0.1.sql)
- [pg_pureu--0.1.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pureu--0.1.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/CHANGELOG.md)

`pg_pureu` 在 PostgreSQL 中执行非受信任的 Pure 标量函数，并提供 SPI 数据库访问能力。它属于 `pg_pure` 0.12.2 分发，SQL 版本为 0.1。只有超级用户才能用该语言创建函数，因为 Pure 可以通过 `extern` 调用任意原生函数。

### 核心流程

```sql
CREATE EXTENSION pg_pureu;
CREATE FUNCTION pure_factorial(n int) RETURNS numeric
LANGUAGE pg_pureu AS $$ foldl (*) 1L (1..n) $$;
SELECT pure_factorial(30);
```

扩展不可迁移，需要 PostgreSQL 17–19、适合嵌入的 libpure 分支及其前导库。`numeric` 在 Pure 中使用精确大整数或有理数；小数结果返回时按 PostgreSQL 的 numeric 显示精度舍入。机器整数在最终的范围检查之前就可能发生运算回绕，因此中间值可能增大时应使用大整数。

### 对象与数据库访问

语言安装调用、内联和验证处理函数。支持的 SQL 标量类型包括 smallint/integer/bigint、浮点、numeric、布尔与文本。SQL NULL 表示为 `sql::null`，文本返回值必须是 Pure 字符串。

`sql::query` 和 `sql::exec` 访问数据库，`sql::notice` 与 `sql::warning` 输出消息。数据库错误会成为带有 SQLSTATE 和消息的 `sql::error`，未捕获的异常会转为 SQL 错误。分发版本 0.6.0 支持将不含 NULL 元素的一维、二维 `float8[]` 数组映射为 Pure 双精度矩阵，超过二维会被拒绝。0.6.0 已实现参数化 SPI 和集合返回函数；0.11.0 起已支持 DML 触发器。不要把不可信值直接拼进 SQL 字符串。

### 配置与故障边界

配套语言同样使用 `pg_pure` 动态库。可选的 `shared_preload_libraries` 加载需要重启，但主进程预热不能消除派生后端首次调用的初始化成本；连接池可避免重复初始化。`pg_pure.using` 默认加载 `math`。已实现查询取消和栈溢出钩子，但通过 `eval` 建立的全局定义不具备事务性，回滚后仍然存在。

适合嵌入的 libpure 分支 ab12de13 或更新修订会隐藏 LLVM 符号，支持正常的 PostgreSQL JIT；早期 JIT 不兼容建议不再适用。受信任的配套语言 `pg_pure` 现已能在独立安全模式解释器中运行，但不会限制非受信任语言执行原生代码的能力。0.6.0 的已编译求解器 `gsl::linalg::cholesky_solve` 需要匹配的 Pure 模块。非受信任函数体可通过 `using` 导入已安装模块，受信任函数体则依赖 DBA 的许可列表。应部署匹配库并替换加载旧版库的会话；SQL 版本 0.1 本身不能标识分发版本。


### 0.7.0 发行版

`bytea` 映射为 Pure 整数行矩阵，可保留包括 NUL 字节在内的任意二进制数据；元素超出 0..255 时会报错。域类型参数与结果按基础类型转换，同时执行域约束。此前 0.6.1 修复 numeric 精度、符号和显示精度转换；0.6.2 拒绝受信任函数体及 DO 块逃出单表达式包装、向同一后端的其他函数泄露规则。应部署修正后的动态库并替换旧会话，SQL 版本仍为 0.1。

### 分发版本 0.8.0

分发版本 0.8.0 保留 SQL 版本 0.1，新增经过测试的 `mpfr`、`dict` 和 `rational` 模块。非受信任语言的函数体可使用 `using mpfr;`；受信任语言则必须由 DBA 通过 `pg_pure.using` 允许该模块。仍须安装匹配的上游库。本次发布未将 `csv`、`xml`、`stllib` 或 `glpk` 列入已测试集合。SQL 版本未变，无法据此判断当前实现，因此仍需替换库并回收旧会话。

### 发行版 0.9.0

SQL 版本仍为 0.1。参数化的 `sql::query` 与 `sql::exec` 现在透明缓存每后端最多 128 个计划，键由 SQL 文本及推断的参数类型组成。引用对象、搜索路径或角色变化时，PostgreSQL 会重新验证计划。API 不变，仍须按现有会话回收或重启流程替换已加载动态库。

### 0.10.0 中限定于调用期的流式读取

`sql::stream` 返回由 SPI 游标支撑的惰性 Pure 列表，随消费按批取行，可接受查询或带参数的查询。流只在创建它的函数调用内有效；调用返回后再求值会抛出 `sql::error`。它不是可供后续 SQL 语句继续读取的持有游标。SQL 扩展版本仍为 0.1。

### DML 触发器与分发版本 0.12.0

分发版本 0.12.0 保留 SQL 版本 0.1。自 0.11.0 起，返回 `trigger` 的函数支持行级与语句级 DML 触发器。函数体可读取 `new`、`old` 和 `tg`；不存在的行表示为 `sql::null`。BEFORE 行级触发器返回记录以替换其中指定的列，或返回 `sql::null` 跳过操作；AFTER 与语句级触发器忽略返回值。事件触发器及过程事务控制仍不支持。

0.12.0 修复了结果类型转换报错路径中的释放后使用问题。安装匹配动态库并回收已加载旧实现的会话；未变化的 SQL 版本本身不能标识实际分发版本。

### 分发版本 0.12.1

Nix flake 现在为 PostgreSQL 17、18、19 构建扩展，并在服务器启用 JIT 时运行两种语言的回归测试。这表示构建支持，并不代表所有软件仓库都有对应包。使用 `gsl::linalg` 等模块时，须把服务器的 `PURELIB` 指向已安装模块目录；仅使用前导库不需要此设置。flake 不运行 TAP 测试。SQL 版本仍为 0.1。

### 发行版 0.12.2

非受信任语言的 SQL 版本仍为 0.1。更新共享库时一并安装配套的已修补 `libpure` 运行时。SQL 0.2 的权限调整仅适用于同包的 `pg_pure` 扩展。
