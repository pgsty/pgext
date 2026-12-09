## 用法

来源：

- [README.md](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/README.md)
- [s3_copy_fdw.control](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/s3_copy_fdw.control)
- [s3_copy_fdw--0.0.1.sql](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/s3_copy_fdw--0.0.1.sql)
- [LICENSE](https://github.com/eligoenergy/s3_copy_fdw/blob/6e664b6e40e713629132fdad07835f124a4210ea/LICENSE)

通过 PostgreSQL 的 COPY 解析器流式读取 S3 上的 CSV 对象。

### 启用与使用

```sql
CREATE EXTENSION s3_copy_fdw;
CREATE SERVER s3_data FOREIGN DATA WRAPPER s3_copy_fdw OPTIONS (region 'us-east-1');
```

这一只读原型面向 PostgreSQL 15–18，并需要支持 AWS SigV4 的 libcurl。通过用户映射提供权限受限的 `access_key` 和 `secret_key`，临时凭据还需 `session_token`。定义与 CSV 匹配的外部表列，并配置 `bucket` 和 `key`。对象端点使用 HTTPS。
