## 用法

来源：

- [README.md](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/README.md)
- [molecular_formulas.control](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/extensions/postgres/molecular_formulas.control)
- [Cargo.toml](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/extensions/postgres/Cargo.toml)
- [lib.rs](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/extensions/postgres/src/lib.rs)
- [LICENSE](https://github.com/earth-metabolome-initiative/molecular-formulas/blob/d46bf005bebcb56c6fe3280691f6184ad4aaec56/LICENSE)
- [Earlier EMI artifact](https://github.com/earth-metabolome-initiative/emi-monorepo/blob/9167c187f6a6f91f629187e3c3768c54f4eb0703/web/web_common/molecular_formulas/README.md)

`molecular_formulas` 0.4.0 在 PostgreSQL 15–19 上提供分子式验证以及元素和同位素检索键。

### 验证分子式文本

```sql
CREATE EXTENSION molecular_formulas;
CREATE TABLE samples (formula text NOT NULL CHECK (must_be_molecular_formula(formula)));
SELECT mf_presence('H2O');
```

安装匹配的共享库，以超级用户身份创建扩展。`must_be_molecular_formula` 拒绝格式错误的文本，`mf_presence` 返回适合建立 GIN 表达式索引的整数键。旧 monorepo 扩展产物与独立构建之间没有文档化的升级路径。
