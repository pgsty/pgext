## 用法

来源：

- [pg_pure--0.1--0.2.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure--0.1--0.2.sql)
- [README.md](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/README.md)
- [pg_pure.control](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure.control)
- [pg_pureu.control](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pureu.control)
- [pg_pure--0.1.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pure--0.1.sql)
- [pg_pureu--0.1.sql](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/pg_pureu--0.1.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_pure/pg_pure-0.12.2/CHANGELOG.md)

`pg_pure` 在 PostgreSQL 17–19 中提供 Pure 过程语言和 SPI 访问。发行版 0.12.2 使用 SQL 版本 0.2。扩展不可迁移，仅超级用户可安装。

### 核心流程

```sql
CREATE EXTENSION pg_pure;
CREATE FUNCTION pure_factorial(n int) RETURNS numeric
LANGUAGE pg_pure AS $$ foldl (*) 1L (1..n) $$;
SELECT pure_factorial(30);
```

PostgreSQL 将此语言标记为受信任语言。只向足以托付服务器进程的角色授予 `USAGE`。

### 类型与数据库访问

标量类型包括整数、浮点、numeric、布尔与文本。SQL NULL 用 `sql::null` 表示。精确 `numeric` 值使用 Pure 大整数或有理数；中间运算可能超出机器整数范围时应使用大整数。

`float8[]` 映射为稠密 Pure 双精度矩阵：一维数组成为行向量，二维数组成为矩阵。NULL 元素和超过二维的数组会被拒绝。`sql::query`、`sql::exec`、`sql::notice` 与 `sql::warning` 提供数据库访问与消息，数据库错误会转为 `sql::error`。已支持参数化 SPI 和集合返回函数；0.11.0 起已支持 DML 触发器。不要把不可信值直接拼入 SQL 字符串。

### 沙箱与模块

安全模式拒绝 `extern`、内联 C、`eval`/`evalcmd`、任意原生或未获准的 `using`，以及危险的前导库操作。受信任与非受信任语言使用相互独立的后端本地解释器。非受信任的配套语言 `pg_pureu` 仍可执行原生代码，必须限于超级用户。

DBA 通过 `pg_pure.using` 选择模块，默认值为 `math`。使用 0.6.0 的已编译 GSL Cholesky 求解器时，应安装匹配的 Pure 模块，并通过该设置预载和允许模块：

```ini
pg_pure.using = 'math gsl::linalg'
```

完成配置后，受信任函数体可直接调用 `gsl::linalg::cholesky_solve`。受信任函数体中的命名空间导入 `using gsl::linalg` 仍会被 libpure 的模块路径检查拒绝，应使用 DBA 管理的设置。

### 运行与升级

两个语言均加载 `pg_pure` 库。可选的 `shared_preload_libraries` 加载需要重启，但上游测量表明主进程预热不能消除派生后端首次调用的初始化成本；连接池可避免反复支付这项成本。要求使用的 libpure 分支隐藏了 LLVM 符号，早期要求禁用 PostgreSQL JIT 的建议已过时。应部署匹配的扩展与 libpure 文件，并替换已加载旧库的进程。分发版本 0.6.0 不改变 SQL 版本 0.1，因此不能单凭该版本判断实际加载的库。

### 0.6.0 发行版

0.6.0 为 `sql::query` 与 `sql::exec` 增加参数数组，通过 SPI 绑定 Pure 值，不再把值拼接进 SQL 文本。它还支持从 Pure 列表或在函数体内有界的惰性流返回 `RETURNS SETOF` 标量或数组结果。函数外层的 `LIMIT` 不会限制无界流，因此应在 Pure 函数体内设置边界。受信任语言仍不可迁移，并继续使用 DBA 管理的模块白名单。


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

### 升级到 SQL 0.2

安装 0.12.2 发行说明指定的已修补 `libpure` 版本。执行 `ALTER EXTENSION pg_pure UPDATE`，撤销 `PUBLIC` 的语言使用权限。另行检查显式授权。安全模式无法隔离恶意代码。
