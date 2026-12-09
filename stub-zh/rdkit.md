## 用法

来源：

- [Cartridge documentation](https://github.com/rdkit/rdkit/blob/Release_2026_09_3/Docs/Book/Cartridge.md)
- [Control](https://github.com/rdkit/rdkit/blob/Release_2026_09_3/Code/PgSQL/rdkit/rdkit.control)
- [SQL template](https://github.com/rdkit/rdkit/blob/Release_2026_09_3/Code/PgSQL/rdkit/rdkit.sql.in)
- [Upgrade script](https://github.com/rdkit/rdkit/blob/Release_2026_09_3/Code/PgSQL/rdkit/update_sql/rdkit--4.7.0--4.8.0.sql.in)

`rdkit` 提供分子类型、子结构搜索、指纹和化学描述符。本文依据 RDKit 2026.09.3 随附的 PostgreSQL cartridge。

### 创建扩展

```sql
CREATE EXTENSION rdkit;
```

该 cartridge 会增加 `mol`、`bfp` 和 `sfp` 等化学类型。

### 核心搜索操作符

cartridge 文档覆盖了以下内容：

- `@>` 和 `<@`：用于子结构匹配。
- `@=`：用于分子精确相等判断。
- `%`、`<%>` 和 `<#>` 这一类指纹相似度与 KNN 操作符：用于相似性搜索。

这些操作通常会和建在指纹列上的 GiST 索引一起使用。

### 指纹与相似度

文档中常见的 SQL 指纹函数包括 `morgan_fp`、`morganbv_fp`、`featmorgan_fp`、`rdkit_fp`、`atompair_fp`、`torsion_fp`、`layered_fp` 和 `maccs_fp`。

cartridge docs 中的示例：

```sql
SELECT tanimoto_sml(
  morganbv_fp('c1ccccc1'::mol),
  morganbv_fp('c1ccccc1O'::mol)
);
```

### 描述符与校验

cartridge docs 还公开了校验与描述符辅助函数，例如：

- `is_valid_smiles()`
- `is_valid_ctab()`
- `is_valid_smarts()`
- `mol_amw()`
- `mol_hba()`
- `mol_numrings()`

这些函数构成了 SQL 层面对分子结构做分析时最主要的用户接口。

### 版本与升级边界

RDKit 2026.09.3 内含的 SQL 扩展版本为 `4.8.0`。从 SQL 4.7.0 升级时，上游脚本会调整函数代价，包括 `fmcs_smiles` 的 `COST 100`。
