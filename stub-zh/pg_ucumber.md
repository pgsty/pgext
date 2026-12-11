## 用法

来源：

- [README.md](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/README.md)
- [extensions/postgres/pg_ucumber.control](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/pg_ucumber.control)
- [LICENSE](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/LICENSE)
- [extensions/postgres/src/lib.rs](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/src/lib.rs)
- [extensions/postgres/Cargo.toml](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/Cargo.toml)
- [extensions/postgres/tests/diesel.rs](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/extensions/postgres/tests/diesel.rs)
- [ucum/LICENSE.md](https://github.com/LucaCappelletti94/ucumber/blob/e527f3efd456925c6a87f71c92ec803258f1de32/ucum/LICENSE.md)

`pg_ucumber` 0.1.0 将 UCUM 单位操作提供为不可变、严格且支持并行的 SQL 函数。扩展声明支持 PostgreSQL 15–19，需要超级用户安装且不可迁移模式。

### 校验与转换

```sql
CREATE EXTENSION pg_ucumber;
SELECT ucum_is_valid('kg/(m.s2)');
SELECT ucum_is_strict('m+2');
SELECT ucum_is_commensurable('Cel', 'K');
SELECT ucum_convert(100.0, 'Cel', '[degF]');
SELECT ucum_is_same_unit('km', '1000.m');
SELECT ucum_is_ratio_scale('Cel');
SELECT ucum_coherent_unit('mmol/L');
```

`ucum_is_valid` 和 `ucum_is_strict` 对无效文本返回假。其他单位操作遇到无效单位时抛出 SQLSTATE `22P02`。转换返回 `float8`；单位不兼容、输入非有限值或定义域错误使用 `22023`，结果超出范围使用 `22003`。NULL 输入返回 NULL。

可通约不代表单位相同；带偏移或非线性的单位应通过转换函数处理。扩展代码采用 MIT 许可证，随附 UCUM 定义保留独立上游条款。未要求预加载，也未定义自有配置参数。
