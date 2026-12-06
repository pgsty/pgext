## 用法

来源：

- [README.md](https://github.com/NBrain-Studio/nbrain-mena-postgres/blob/3182863c0438728391ff32866740b9a78087d9ab/README.md)
- [META.json](https://github.com/NBrain-Studio/nbrain-mena-postgres/blob/3182863c0438728391ff32866740b9a78087d9ab/META.json)
- [nbrain_mena.control](https://github.com/NBrain-Studio/nbrain-mena-postgres/blob/3182863c0438728391ff32866740b9a78087d9ab/nbrain_mena.control)
- [nbrain_mena--1.0.0.sql](https://github.com/NBrain-Studio/nbrain-mena-postgres/blob/3182863c0438728391ff32866740b9a78087d9ab/sql/nbrain_mena--1.0.0.sql)
- [LICENSE](https://github.com/NBrain-Studio/nbrain-mena-postgres/blob/3182863c0438728391ff32866740b9a78087d9ab/LICENSE)

`nbrain_mena` 1.0.0 提供 SQL 与 PL/pgSQL 函数，用于发票字段编码、部分税额计算和标识符检查。上游列出的兼容版本为 PostgreSQL 13–17。control 与版本化 SQL 按普通扩展安装；上游对托管平台的描述不能证明平台已提供此扩展。

### 启用与调用

将 control 和 SQL 文件安装到服务器后，由具有相应权限的角色创建扩展。control 允许迁移模式，但未标记为受信任。数据库需提供 PL/pgSQL；无需共享库、预加载或重启。

```sql
CREATE EXTENSION nbrain_mena;
SELECT nbrain_is_valid_saudi_vat('300123456789003');
SELECT * FROM nbrain_calculate_mena_vat('BH', 200.000);
SELECT nbrain_is_valid_arab_iban('SA0380000000608010167519');
```

### 函数与限制

`nbrain_zatca_tlv_qr` 将五个发票字段编码为 UTF-8 TLV，返回单行 Base64，而非绘制好的二维码。它检查沙特增值税号码的形式，并拒绝超过 255 字节的字段；它不验证时间戳含义，也不实现完整电子发票协议。

`nbrain_calculate_mena_vat` 返回 `rate_pct`、`decimals`、`net_out`、`vat_out` 和 `gross_out`。税率和国家列表硬编码在所核对 SQL 中；不支持的国家代码会报错。投入业务使用前，应独立核对适用税率与舍入规则。

`nbrain_is_valid_saudi_vat`、`nbrain_is_valid_uae_trn`、`nbrain_is_valid_egypt_rin` 和 `nbrain_is_valid_morocco_ice` 仅检查字符串模式，不查询注册状态。`nbrain_is_valid_arab_iban` 检查格式和 MOD-97，对十个国家前缀设置明确长度限制；它没有排除所有其他前缀，也不能确认账户存在。

函数声明为严格函数，输入为空时返回空值。源码只提供初始安装脚本，没有版本间升级脚本。升级前应审阅后续 SQL 迁移及依赖应用的行为。
