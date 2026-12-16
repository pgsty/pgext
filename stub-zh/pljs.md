## 用法

来源：

- [PGSTY 1.0.7 RPM（PG18，EL9）](https://repo.pigsty.io/yum/pgsql/el9.x86_64/pljs_18-1.0.7-1PGSTY.el9.x86_64.rpm)
- [PGDG DEB 软件包](https://apt.postgresql.org/pub/repos/apt/pool/main/p/pljs/)
- [README.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/README.md)
- [pljs.control](https://api.pgxn.org/src/pljs/pljs-1.0.7/pljs.control)
- [pljs.sql](https://api.pgxn.org/src/pljs/pljs-1.0.7/pljs.sql)
- [Makefile](https://api.pgxn.org/src/pljs/pljs-1.0.7/Makefile)
- [FUNCTIONS.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/docs/FUNCTIONS.md)
- [TYPES.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/docs/TYPES.md)
- [CHANGELOG.md](https://api.pgxn.org/src/pljs/pljs-1.0.7/docs/CHANGELOG.md)
- [pljs.c](https://api.pgxn.org/src/pljs/pljs-1.0.7/src/pljs.c)

`pljs` 1.0.7 使用 QuickJS JavaScript 引擎运行 PostgreSQL 函数。上游 README 描述支持 PostgreSQL 14 及以后版本；1.0.6 新增 PostgreSQL 19 支持，1.0.7 将测试矩阵扩展至 14、15。升级已有函数前应检查下文的类型转换变化。

### 创建函数

由超级用户将扩展安装到 `pg_catalog`。它创建可信过程语言，但安装扩展本身仍需超级用户，且不允许重定位。不要求共享预加载。

```sql
CREATE EXTENSION pljs;
CREATE FUNCTION js_add(a integer, b integer) RETURNS integer
LANGUAGE pljs AS $$ return a + b; $$;
SELECT js_add(1, 2);
DO $$ pljs.elog(NOTICE, "Hello, World!"); $$ LANGUAGE pljs;
SELECT pljs_version();
```

函数遵循 PostgreSQL 的常规权限。`pljs_info()` 返回运行时内存信息，但安装 SQL 撤销了其 PUBLIC 权限，应按实际需要授权。

### SQL 访问与资源

`pljs.execute(sql, args)` 使用位置参数执行 SQL，返回结果行或受影响行数。`pljs.prepare(sql, types)` 创建可复用计划，用完后应调用 `plan.free()`。计划还支持 `plan.cursor(args)`，游标提供 `fetch()`、`move()` 和 `close()`。

```sql
CREATE FUNCTION js_lookup(value integer) RETURNS integer
LANGUAGE pljs AS $$
    var plan = pljs.prepare('SELECT $1::integer + 1 AS result', ['integer']);
    try {
        return plan.execute([value])[0].result;
    } finally {
        plan.free();
    }
$$;
SELECT js_lookup(41);
```

`pljs.subtransaction(callback)` 在子事务中运行回调，使 JavaScript 能捕获其中的 PostgreSQL 错误。1.0.6 中，捕获的 PostgreSQL 错误通过 `e.sqlstate` 提供 SQLSTATE，重新抛出该对象会保留原 SQLSTATE。游标错误和 `pljs.return_next()` 的错误可被捕获，不会悄悄破坏外层 SPI 连接。

### 其他接口

`pljs.return_next(row)` 为集合返回函数输出行，返回对象必须匹配声明的结果列。`pljs.find_function(name)` 在执行权限检查后解析另一个 PLJS 函数。`pljs.elog(level, message)` 输出 PostgreSQL 消息。触发器函数接收触发器上下文，并可在 1.0.6 中执行 SQL。窗口函数通过 `pljs.get_window_object()` 访问分区位置、行数、同级行比较、参数和分区本地状态。

### 配置

版本化实现将 `pljs.execution_timeout` 定义为按秒计的用户级设置，默认 300，范围 1–65536。`pljs.memory_limit` 是按 MB 计的超级用户设置，默认 512，范围 64–3096；修改后会更新已初始化的运行时。`pljs.start_proc` 指定用户 JavaScript 上下文初始化时调用的函数，并检查执行权限。这些设置作用于会话或服务器配置，内存限制应按每个后端规划，不能视为集群总预算。

### 1.0.6 升级边界

本版修复游标和内存安全故障、Linux 上 `localeCompare()` 与 `normalize()` 导致的崩溃、复合集合返回结果、触发器 SQL 访问及可变参数传递。安装新版本后应替换仍使用旧库的会话，用 `pljs_version()` 核实加载版本；源码 Makefile 生成的是全新安装 SQL，不能假定它提供任意版本间的 SQL 升级路径。

应检查已有 JavaScript 是否依赖以下旧行为：

- `bytea` 现在以 `Uint8Array` 传入，保留任意字节；原先将其当作 UTF-8 文本处理的代码需要显式转换。
- `int8` 以 `BigInt` 传入；返回 JSON 前应显式转换，因为普通 JSON 序列化拒绝 `BigInt`。
- 没有专用转换器的类型使用自身文本输入输出。枚举、`money` 和 OID 别名现在可能以字符串传入；需要数值 OID 时，在 SQL 中将 OID 别名转换为 `oid`。
- 域遵循基础类型的转换并检查约束。JSON 域现在传入已解析值，布尔域传入布尔值；返回复合值或触发器列时也检查类型修饰符。

替换旧安装前应测试受影响的函数及存储数据转换；修复转换器不会自动修复此前被错误转换的数据。


### 1.0.7 版本

1.0.7 修复了 1.0.6 的问题，改进了大端平台支持，并将 PostgreSQL 14/15 加入测试矩阵。请复测受影响的类型转换，重新连接仍在使用旧库的会话。

PGSTY 和 PGDG 的 1.0.7 软件包提供新安装脚本 `pljs--1.0.7.sql`，未提供从 1.0.6 升级的脚本。计划原地升级前请检查升级路径。若查询结果为空，PostgreSQL 无法在这两个版本间直接升级。请保留现有的 PL/JS 函数及其依赖关系。

```sql
SELECT p.path
FROM pg_available_extensions AS a
CROSS JOIN LATERAL pg_extension_update_paths(a.name) AS p
WHERE a.name = 'pljs'
  AND p.source = '1.0.6' AND p.target = '1.0.7'
  AND p.path IS NOT NULL;
```
