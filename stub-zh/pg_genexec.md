## 用法

来源：


- [README.md](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/README.md)
- [extension/pg_genexec.control](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/pg_genexec.control)
- [extension/pg_genexec--0.1.sql](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/pg_genexec--0.1.sql)
- [extension/Makefile](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/Makefile)
- [extension/src/pg_genexec.c](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/src/pg_genexec.c)
- [extension/src/sql_api.c](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/src/sql_api.c)
- [extension/src/query.c](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/src/query.c)
- [extension/src/verifier.c](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/extension/src/verifier.c)
- [docs/usage/configuration.md](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/docs/usage/configuration.md)
- [docs/usage/getting-started.md](https://github.com/protectione055/pg_genexec/blob/e64c4c8df2a8290f6d0c48751b8b565737e5122b/docs/usage/getting-started.md)

`pg_genexec` 0.1 是实验性 C 扩展，为部分单表聚合查询提供经验证的自适应执行。它使用受限 JSON 中间表示、字节码执行器和 LLVM MCJIT 内核。所审阅源码文档支持 PostgreSQL 16、17；可选离线 CLI 要求 Python 3.10 或更新版本。

### 加载并检查查询

PostgreSQL 与 LLVM 库就绪后，由超级用户安装可迁移扩展。安装脚本会在当前会话加载库；其他查询会话也需加载，才能启用规划器钩子。此会话工作流不要求共享预加载或服务器重启。

```sql
CREATE EXTENSION pg_genexec;
LOAD 'pg_genexec';
CREATE TABLE genexec_example (category integer NOT NULL, amount bigint NOT NULL);
SELECT genexec_export_context(
  'SELECT category, SUM(amount) FROM genexec_example GROUP BY category'
);
```

`genexec_export_context` 返回查询的模式、类型、参数和守卫上下文。独立 CLI 可以使用已有 IR 文件，也可以请求生成 IR；PostgreSQL 库自身不发起网络请求。向外部模型发送模式或统计信息前，应审阅其数据处理方式。

### 注册、验证与启用

`genexec_verify_and_register(sql_template, ir_json, guards_json, sample_params)` 验证候选，并将样本结果与 PostgreSQL 原生执行器比较。它返回 `ok`、`plan_id`、`error_msg`、`pg_ms` 和 `gen_ms`。成功的计划以 `enabled = false` 写入 `pg_genexec_plans`；仅对返回且经过审阅的标识符调用 `genexec_enable`，或通过 `genexec_disable` 将其禁用。

```sql
SELECT plan_id, enabled, pg_baseline_ms, gen_best_ms
FROM pg_genexec_plans ORDER BY plan_id DESC;
SET pg_genexec.enabled = off;
SET pg_genexec.jit = off;
```

这两个设置默认开启，可在会话中修改。前者禁用已注册计划的选择；后者关闭 LLVM 内核，改用字节码执行。注册、启用和禁用函数已撤销公共执行权限，相关表权限仍然必须满足。

### 支持范围与失败边界

启用且匹配的计划会在查询计划中显示为 `Custom Scan (GenExec)`。实现拒绝不支持的查询形态、非堆表、继承子表及启用行安全的关系；注册前检查模式、类型、范围守卫及样本。样本一致不等于证明所有未来输入均正确。应保留原生执行路径，对代表性工作负载作比较，并将此新公开源码视为实验性实现，而非通用查询优化器。
