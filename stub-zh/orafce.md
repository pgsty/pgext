## 用法

来源：

- [README.asciidoc](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/README.asciidoc)
- [orafce.control](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/orafce.control)
- [orafce--4.17.sql](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/orafce--4.17.sql)
- [orafce--4.16--4.17.sql](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/orafce--4.16--4.17.sql)
- [file.c](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/file.c)
- [math.c](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/math.c)
- [sql/orafce.sql](https://github.com/orafce/orafce/blob/273288a02a6996882ff1b32b325241e9c85fc861/sql/orafce.sql)
- [PGXN 4.17.4](https://pgxn.org/dist/orafce/4.17.4/)

`orafce` 提供兼容 Oracle 的函数、类型与工具包。发行版 4.17.4 使用控制文件和 SQL 扩展版本 4.17；两个版本号分别描述不同层次。

### 核心工作流

```sql
CREATE EXTENSION orafce;
SELECT oracle.add_months(date '2026-01-31', 1);
SELECT oracle.nvl(NULL::text, 'fallback');
SELECT oracle.decode(1, 1, 'one', 2, 'two', 'other');
SELECT dbms_output.enable();
SELECT dbms_output.put_line('Hello');
SELECT * FROM dbms_output.get_line();
```

### 类型与工具包

需要在 Oracle 风格日期中保留时分秒时，应使用 `oracle.date`。日期函数包括 `oracle.add_months`、`oracle.last_day`、`oracle.next_day`、`oracle.months_between` 及舍入、截断操作。应显式限定 `oracle.decode`、`oracle.greatest` 和 `oracle.least` 的模式，否则 PostgreSQL 解析器可能采用内置语义。

`dbms_output` 管理缓冲输出；`dbms_pipe` 与 `dbms_alert` 支持会话通信。`dbms_sql` 提供动态游标和带类型的列值读取。`dbms_utility`、`dbms_assert`、`plvstr`、`plvchr` 与 `plvsubst` 提供诊断、校验及字符串辅助功能。这些兼容函数不会将 PostgreSQL 变成 Oracle，也不提供 Oracle 过程语言运行时。

### 文件访问与 4.16.12 变更

`utl_file` 在管理员配置的允许目录内访问服务端文件；应限制授权与文件系统权限。实现会拒绝路径规范化后仍然存在的父目录引用，文件路径应避免使用父目录引用。4.16.12 发布说明明确列出的修复是 `dbms_sql` 可能发生的崩溃。

安装需要超级用户，并创建固定模式；无需预加载。修改 `search_path` 前应遵循上游配置说明。4.16 系列修补版没有改变 SQL 版本；升级到 4.17 系列则需要执行对应的 SQL 升级。应按需重新连接以使用更新后的共享库，并对照实际安装的发行版验证行为。

### 4.16.13 修补

发行版 4.16.13 进一步修复可能发生的 `dbms_sql` 崩溃。control 版本仍为 4.16，应更新共享库发行版，不要使用不存在的 4.16.13 SQL 升级版本。

### 4.17 兼容对象

发行版 4.17.1 新增 `utl_raw` 字节操作，包括 `utl_raw.cast_to_raw`、`utl_raw.cast_to_varchar2`、`utl_raw.substr` 和按位函数。`utl_raw.substr` 会拒绝空值、非法起点、非正长度及越过末尾的范围。还新增 `oracle.hextoraw`、`oracle.rawtohex`、`oracle.empty_clob`、`oracle.empty_blob` 和 `oracle.from_tz`。USER_TABLES 与 USER_TAB_COLUMNS 现仅返回当前模式的对象。安装新发行版后执行 `ALTER EXTENSION orafce UPDATE TO '4.17'`，并重新连接以使用新库。

### 4.17.4 的舍入规则

当商恰好位于两个整数的中点时，`oracle.remainder` 现在选择相邻的偶数来计算余数。依赖这种情况下余数符号的应用应复核结果。下面两个调用依次返回 `1` 和 `-1`。

```sql
SELECT oracle.remainder(5, 2), oracle.remainder(3, 2);
```
