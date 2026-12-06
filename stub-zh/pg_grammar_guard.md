## 用法

来源：

- [CHANGELOG 0.5.0](https://github.com/Manuelreyesbravo/pg_grammar_guard/blob/v0.5.0/CHANGELOG.md)
- [pg_grammar_guard--0.4.10--0.5.0.sql](https://github.com/Manuelreyesbravo/pg_grammar_guard/blob/v0.5.0/pg_grammar_guard--0.4.10--0.5.0.sql)
- [README.md](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/README.md)
- [pg_grammar_guard.control](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/pg_grammar_guard.control)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/CHANGELOG.md)
- [pg_grammar_guard--0.4.9--0.4.10.sql](https://api.pgxn.org/src/pg_grammar_guard/pg_grammar_guard-0.4.10/pg_grammar_guard--0.4.9--0.4.10.sql)

`pg_grammar_guard` 0.4.10 根据目录标识符生成 GBNF 或 JSON Schema，并监测已批准语法的漂移。它以纯 SQL 实现，要求 `pg_living_assertions` 0.5.6 或更新版本（建议至少 0.5.10）。

### 核心用法

```sql
CREATE EXTENSION pg_grammar_guard CASCADE;
CREATE TABLE public.grammar_demo (id integer, label text);
SELECT grammar_guard.grammar_for_json(ARRAY[
  ROW('column', 'enum',
      grammar_guard.catalog_columns('public.grammar_demo'), true)
]::grammar_guard.grammar_field[]);
```

### 运行边界

`grammar_guard.catalog_tables()` 与 `grammar_guard.catalog_columns()` 提供目录名称，`grammar_guard.grammar_for_json()` 组合带类型的字段、嵌套结构与有界数组。`grammar_guard.watch()` 保存重建语法的 SQL，`grammar_guard.check_grammar()` 与认可状态比较，结果见 `living_assertions.status`。生成查询使用作者的搜索路径并以作者身份执行。NULL 输入、空或重复字段名、空 pivot 及无效边界会被拒绝，`max_items` 上限为 1000。0.4.8 改变了规范化指纹，有序目录列表也可能使已有监测首次检查失效，应核实后重新批准。语法只约束合法词元，不保证语义正确或访问授权；仅登记可信 SQL。无需预加载。Apache-2.0 从 0.4.4 开始适用，更早版本保留原许可证。

### 当前兼容性

0.4.10 更新文档及已测试的兼容性，不改变 SQL 对象。上游记录的范围为 PostgreSQL 11–19。提供的 0.4.9 至 0.4.10 SQL 升级只推进扩展版本，上述角色权限与依赖要求继续适用。

### 升级到 0.5.0

上游 0.5.0 限制了生成文法中词元之间的空白，并向所有角色授予 `grammar_guard` 模式的使用权限。已有监视项的指纹继续有效。

```sql
ALTER EXTENSION pg_grammar_guard UPDATE TO '0.5.0';
```
