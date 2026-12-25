## 用法

来源：

- [README.md](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/README.md)
- [exponential_fdw.control](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/exponential_fdw.control)
- [lib.rs](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/src/lib.rs)
- [LICENSING.md](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/LICENSING.md)
- [META.json](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/META.json)
- [Cargo.toml](https://github.com/se7enxweb/exponentialcms-pg-fdw/blob/08f59fc3ce76f245ee5bf809a528db8b51fb65dd/Cargo.toml)

`exponential_fdw` 在 PostgreSQL 13–18 中提供对 Exponential CMS 内容 REST API 的查询。安装匹配的库后以超级用户创建扩展，无需预加载或重启。以下示例向上游演示站发送读取请求。在私有环境中请改用获准访问的站点地址。

```sql
CREATE EXTENSION exponential_fdw;
CREATE SERVER demo FOREIGN DATA WRAPPER exponential_fdw
  OPTIONS (base_url 'https://demo.exponential.earth/api/content/v1');
CREATE USER MAPPING FOR CURRENT_USER SERVER demo;
CREATE SCHEMA exp;
IMPORT FOREIGN SCHEMA generic FROM SERVER demo INTO exp;
SELECT id, name FROM exp.exp_search WHERE q = 'healthy' LIMIT 5;
```

匿名访问取决于站点策略。需要认证时，在各自的用户映射上配置 `token`。服务器级令牌会由所有用户共享。用 `page_size` 和 `timeout` 限制单次请求。通用导入会创建 `exp_locations`、`exp_content` 和 `exp_search`。导入带类型的内容类需要读取远程模式的权限。
