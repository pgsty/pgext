## 用法

来源：

- [README.md](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/README.md)
- [ng_postcode.control](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/ng_postcode.control)
- [Cargo.toml](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/Cargo.toml)
- [lib.rs](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/src/lib.rs)
- [LICENSE](https://github.com/adeniyikayodee/ng-postcode/blob/5cba0bbd7eb1e779a696c584256568c89c29a941/native/pg/LICENSE)

为尼日利亚数字邮编及其前缀提供原生类型。

### 启用与使用

```sql
CREATE EXTENSION ng_postcode;
SELECT ng_postcode_format('EK01A03FK01'::ng_postcode);
```

安装与 PostgreSQL 14–18 主版本匹配的构建，并由超级用户创建扩展。`ng_postcode_parse` 对格式错误的文本返回 NULL。用 `ng_postcode_truncate` 按编号段归类，用 `<@` 检查前缀归属。实际地址的分配情况由 NIPOST 服务核实。
