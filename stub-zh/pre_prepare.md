## 用法

来源：

- [README](https://github.com/dimitri/preprepare/blob/v0.10/README.asciidoc)
- [Control](https://github.com/dimitri/preprepare/blob/v0.10/pre_prepare.control)
- [SQL](https://github.com/dimitri/preprepare/blob/v0.10/pre_prepare.sql)
- [C source](https://github.com/dimitri/preprepare/blob/v0.10/pre_prepare.c)
- [Makefile](https://github.com/dimitri/preprepare/blob/v0.10/Makefile)
- [v0.10 release](https://github.com/dimitri/preprepare/releases/tag/v0.10)

`pre_prepare` 在服务端预先准备 SQL 语句，让客户端通过 `EXECUTE` 重用。上游发行版 0.10 保留 SQL 扩展版本 0.4，并移除了 PostgreSQL 9.2 之前版本的支持。预备语句属于各自的后端会话。

### 配置

由超级用户创建扩展。显式调用函数无需预加载或重启。创建语句表，并授予需要使用它的调用者读取权限；表中保存完整的 `PREPARE` 语句。

```sql
CREATE EXTENSION pre_prepare;
CREATE SCHEMA preprepare;
CREATE TABLE preprepare.statements (name text PRIMARY KEY, statement text);
INSERT INTO preprepare.statements VALUES ('test', 'prepare test as select 1');
SET preprepare.relation = 'preprepare.statements';
SELECT prepare_all();
EXECUTE test;
```

### 函数

**`prepare_all()`** -- 从配置的关系中准备所有语句：

```sql
SELECT prepare_all();
```

**`prepare_all('schema.table')`** -- 从指定表准备语句：

```sql
SELECT prepare_all('public.expensive_planning');
```

**`discard()`** -- 类似 `DISCARD ALL` 但不执行 `DEALLOCATE ALL`（保留已准备的语句）：

```sql
SELECT discard();
```

### 配合 PgBouncer 使用

设置 `connect_query` 在每次服务器连接时自动准备：

```ini
[databases]
foo = port=5432 connect_query='SELECT prepare_all();'
```

避免使用 `DISCARD ALL` 作为 `reset_query`（它会释放已准备的语句）。

### 可选的连接初始化

若要在后端连接时准备语句，在 `local_preload_libraries` 中加入 `pre_prepare`，设置 `preprepare.relation`，并开启 `preprepare.at_init`。保留原有库列表，重新加载配置后对新会话生效。显式调用 `prepare_all` 不需要这条初始化路径。

初始化时若存储的语句有误，连接可能以 FATAL 错误失败。关闭 `preprepare.at_init` 并重新加载配置后再重试。只允许可信维护者修改语句表：模块会直接读取其中的 SQL，并以连接角色的权限准备语句。`discard` 会保留预备语句，但仍重置其他会话状态；将其用作连接池重置命令前应验证实际行为。
