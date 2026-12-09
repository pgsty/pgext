## 用法

来源：

- [README.md](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/README.md)
- [helix.control](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/helix.control)
- [helix--0.1.0.sql](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/sql/helix--0.1.0.sql)
- [helix_post_install_ownership.sql](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/sql/helix_post_install_ownership.sql)
- [Makefile](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/Makefile)
- [LICENSE](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/LICENSE)

使外部计算的标签和向量与源行保持一致。

### 启用与使用

```sql
CREATE EXTENSION helix;
```

在 PostgreSQL 16–18 上由超级用户创建扩展，并运行 `helix_post_install_ownership.sql`，为文档中的受限 `helix_owner` 角色设置所有权。注册或修改源表之前设置 `helix.tenant`。独立的 worker 角色分别在不同事务中调用 `helix_ai.claim_job`、`helix_ai.get_job_input` 和 `helix_ai.publish_result`。发布结果时会检查任务租约与源行版本。
