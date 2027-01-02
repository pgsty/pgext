## 用法

来源：

- [CHANGELOG.md](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/CHANGELOG.md)
- [jsonb_delta.control](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/jsonb_delta.control)
- [sql/jsonb_delta--0.4.1--0.5.0.sql](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/sql/jsonb_delta--0.4.1--0.5.0.sql)
- [sql/jsonb_delta--0.5.0.sql](https://github.com/evoludigit/jsonb_delta/blob/33066a3866b7f05cb5b450fba50977ffc9db8da3/sql/jsonb_delta--0.5.0.sql)
- [CHANGELOG.md](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/CHANGELOG.md)
- [jsonb_delta.control](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/jsonb_delta.control)
- [jsonb_delta--0.4.1.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/sql/jsonb_delta--0.4.1.sql)
- [jsonb_delta--0.4.0--0.4.1.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.1/sql/jsonb_delta--0.4.0--0.4.1.sql)
- [CHANGELOG.md](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/CHANGELOG.md)
- [jsonb_delta.control](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/jsonb_delta.control)
- [jsonb_delta--0.4.0.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/sql/jsonb_delta--0.4.0.sql)
- [jsonb_delta--0.3.2--0.4.0.sql](https://github.com/evoludigit/jsonb_delta/blob/v0.4.0/sql/jsonb_delta--0.3.2--0.4.0.sql)
- [官方 README](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/README.md)
- [控制文件](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/jsonb_delta.control)
- [版本化 SQL](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/sql/jsonb_delta--0.3.2.sql)
- [变更日志](https://github.com/evoludigit/jsonb_delta/blob/32e7fd6bc724ffec31350fc3d02dbf50050d832f/CHANGELOG.md)

`jsonb_delta` 0.5.0 提供 JSONB 变更集、按键编辑数组及合并函数。函数返回新的 JSONB 值；保存结果仍然使用普通 PostgreSQL 行更新与 MVCC。

### 核心流程

启用已安装的扩展，然后按键更新数组元素：

```sql
CREATE EXTENSION jsonb_delta;

SELECT jsonb_array_update_where(
  '{"orders":[{"id":1,"status":"new"}]}'::jsonb,
  'orders', 'id', '1'::jsonb,
  '{"status":"shipped"}'::jsonb
);
```

返回结果包含更新后的订单。要保存变更，应在 UPDATE 表达式中使用返回值；单独执行 SELECT 不会修改已存储的文档。

### 主要函数

- `jsonb_apply_changeset(doc, ops)` 按顺序应用 JSONB 编辑数组，支持设置、删除、合并、增量和数组编辑；路径可使用字符串或路径段数组。
- `jsonb_array_update_where` 与 `jsonb_array_delete_where` 根据键及 JSONB 值匹配元素。`jsonb_array_contains_id` 检查元素是否存在；`jsonb_array_insert_where` 支持排序插入。
- `jsonb_array_update_where_batch` 合并单个文档的多次编辑；`jsonb_array_update_multi_row` 接收文档数组并返回结果集。
- `jsonb_smart_patch_scalar`、`jsonb_smart_patch_nested` 与 `jsonb_smart_patch_array` 在不同范围内合并。`jsonb_merge_shallow` 与 `jsonb_merge_at_path` 提供显式合并函数。
- `jsonb_extract_id` 在提取标识符时保留数值精度。

### 兼容性与边界

0.3.x 支持 PostgreSQL 14–18：变更日志明确移除了 PostgreSQL 13，README 徽章与 Cargo 功能标记尚未同步。普通使用不需要共享预加载或重启。控制文件将 superuser 设为 false，但未标记为可信扩展；安装 SQL 会创建 C 语言函数，因此仍需相应权限。

扩展不可重定位。大多数变换函数具有不可变、严格及并行安全属性；具体签名应以版本化 SQL 为准，尤其注意可选参数。每个变更集最多包含 10,000 次操作，路径最多包含 1,000 个段；整数增量溢出会报错。

0.3.0 修复了按数值匹配、文本/UUID 批量键及标识符精度问题。0.3.2 新增 PostgreSQL 18 发布包。SQL 升级仅更新版本号，函数签名和行为与 0.3.1 一致。更早的安装可经过 0.2.0 和 0.3.0 升级。执行 SQL 升级前应安装匹配的二进制，并替换已加载旧库的会话。

### 0.5.0 兼容性

当前版本使用 pgrx 0.20.1，支持 PostgreSQL 15–19。PostgreSQL 14 应继续使用 0.3.2。16 个 SQL 函数的签名保持兼容。在受支持的大版本上安装匹配文件后，执行 `ALTER EXTENSION jsonb_delta UPDATE TO '0.5.0'`。

该版本恢复了数组更新参数的对象类型验证，并对 `jsonb_array_update_where` 恢复文档所述的深度限制。

0.5.0 的 `jsonb_apply_changeset` 会保留未修改数值的精度。早期写入时已丢失精度的文档需要用原始数据重新计算。`jsonb_merge_at_path` 和 `jsonb_smart_patch_nested` 会拒绝超过 200 个元素的路径。
