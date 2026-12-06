## 用法

来源：

- [README.md](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/README.md)
- [jsonb_slice.control](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/jsonb_slice.control)
- [jsonb_slice--0.6.0.sql](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/sql/jsonb_slice--0.6.0.sql)
- [jsonb_slice--0.5.0--0.6.0.sql](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/sql/jsonb_slice--0.5.0--0.6.0.sql)
- [getting-started.md](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/docs/getting-started.md)
- [0.6.0.md](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/docs/releases/0.6.0.md)
- [verify.yml](https://github.com/bilalkah/jsonb_slice/blob/v0.6.0/.github/workflows/verify.yml)

`jsonb_slice` 0.6.0 是研究用途的扩展，在存储形式允许时，可只读取大型 JSONB 值的一个字段或路径，而不读取整个值。上游明确不建议用于生产。CI 覆盖 PostgreSQL 16；优化后的 TOAST 读取路径面向 18 和 19。

### 显式访问函数

由超级用户创建这个可迁移模式的 C 扩展。显式函数和操作符无需预加载：

```sql
CREATE EXTENSION jsonb_slice;
SELECT jsonb_slice_get('{"name":"Ada","active":true}'::jsonb, 'name');
SELECT jsonb_slice_get_text('["first","last"]'::jsonb, -1);
SELECT jsonb_slice_path_text('{"profile":{"name":"Ada"}}'::jsonb,
                             ARRAY['profile','name']);
SELECT '{"profile":{"name":"Ada"}}'::jsonb ~#>> ARRAY['profile','name'];
```

`jsonb_slice_get` 与 `jsonb_slice_get_text` 接受键名或整数下标，负下标从末尾计数。`jsonb_slice_path` 与 `jsonb_slice_path_text` 按文本数组路径遍历。`~>` 与 `~#>` 返回 JSONB，`~>>` 与 `~#>>` 返回 SQL 文本。位置不存在时返回 SQL NULL；JSONB 结果保留 JSON null，文本结果则将其转为 SQL NULL。

### 可选透明模式

在查询规划前加载钩子，再按会话启用：

```sql
LOAD 'jsonb_slice';
SET jsonb_slice.transparent = on;
```

默认关闭。如需持久加载，将库加入 `session_preload_libraries`，保留其他条目并重新连接。创建扩展本身不会在每个会话激活钩子。支持的常见计划表达式中，内置 JSONB 访问函数可以转用扩展；超出遍历范围的表达式继续使用内置实现。

### 存储与升级边界

局部读取要求值位于外部 TOAST 且未压缩。行内或压缩值使用 PostgreSQL 的完整读取函数。透明模式还要求符合条件的关系中，JSONB 列声明为 `STORAGE EXTERNAL`；单独修改该设置不会重写已有值。在 PostgreSQL 18/19 的 heap TOAST 存储上，0.6.0 每次查找复用一次 TOAST 扫描；`jsonb_slice.fetch_path = 'portable'` 可选回旧的切片读取路径。上游不保证普遍加速。

安装匹配文件后，使用提供的 0.5.0 至 0.6.0 升级脚本或更早的顺序升级链，并重新连接以加载新库：

```sql
ALTER EXTENSION jsonb_slice UPDATE TO '0.6.0';
```
