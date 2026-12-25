## 用法

来源：

- [README.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/README.md)
- [helix.control](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/helix.control)
- [helix--0.3.1.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix--0.3.1.sql)
- [helix--0.2.0--0.3.0.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix--0.2.0--0.3.0.sql)
- [helix--0.3.0--0.3.1.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix--0.3.0--0.3.1.sql)
- [helix_post_install_ownership.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix_post_install_ownership.sql)
- [setup.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/docs/setup.md)
- [api.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/docs/api.md)
- [CHANGELOG.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/CHANGELOG.md)

`helix` 0.3.1 使外部计算的标签和向量与源行保持一致。这是适用于 PostgreSQL 16–18 的测试发行版，提供变更捕获、租约和结果发布校验；模型工作进程仍由应用运行。

### 安装与角色设置

由超级用户创建扩展，再在同一数据库执行附带的所有权脚本。`helix_owner` 必须为 NOLOGIN、NOSUPERUSER、NOBYPASSRLS。按文档授予它 schema 和表权限，并分别为应用角色、工作进程授权。

```sql
CREATE EXTENSION helix;
```

执行已安装的 `helix_post_install_ownership.sql`，随后检查：

```sql
SELECT * FROM helix_ai.check_install();
SELECT * FROM helix_ai.status;
```

在 `helix_ai.tenant_member` 中添加应用成员资格，并通过 `helix_ai.worker_grant` 限定每个工作进程的范围。设置 `helix.tenant` 仅选择租户，不会授予成员资格。不要用 NULL 通配授权替代明确的角色设计。

### 注册与工作循环

`helix_ai.register_source` 按主键表、模型及其修订和流水线注册。可选的跟踪列同时限制变更检测范围与工作进程输入。注册不会为已有行排队，应调用 `helix_ai.backfill` 直到返回零。新变更自动捕获，并通过生成的表视图和状态视图呈现。

工作进程依次调用 `helix_ai.claim_job`、`helix_ai.get_job_input` 和 `helix_ai.publish_result`，每次调用使用独立事务。发布校验授权、租约、源摘要与代次、模型和流水线。`helix_ai.fail_job` 释放失败租约以便重试。所有者可定期用 `helix_ai.purge_jobs` 清理已关闭任务。指定维度的结果必须为长度匹配的数值数组。

### 升级到 0.3.1

暂停对已注册表的写入。以超级用户执行 `ALTER EXTENSION helix UPDATE TO '0.3.1'`，再次运行所有权脚本，再检查 `helix_ai.check_install()`。升级可能将结果重新排队。若存在继承子表、受跟踪的虚拟生成列或 `reg*` 类型，或者所有者会执行不受信任的代码，升级会中止。请勿将其他角色授予 `helix_owner`。工作进程必须用领取租约的角色发布结果。

注册分区父表。挂接分区后要补填已有行，每批从上一次的键继续。导入时如果禁用了触发器，使用 `p_restart => true` 开始新一轮补填。恢复转储前先恢复引用的角色，之后重新设置所有权。
