## 用法

来源：


- [pg_tviews.control](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/pg_tviews.control)
- [Cargo.toml](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/Cargo.toml)
- [CHANGELOG.md](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/CHANGELOG.md)
- [docs/reference/api.md](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/docs/reference/api.md)
- [docs/reference/ddl.md](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/docs/reference/ddl.md)
- [docs/reference/owner-frame.md](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/docs/reference/owner-frame.md)
- [docs/operations/upgrade.md](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/docs/operations/upgrade.md)
- [docs/operations/performance-tuning.md](https://github.com/fraiseql/pg_tviews/blob/e27fbc48aae2ff18caa8a0daa5b5ef424a57369b/docs/operations/performance-tuning.md)

`pg_tviews` 根据分析后的查询与基础表触发器，在事务中维护派生的 TVIEW 表。本文对应预发布版本 0.1.0-beta.42，当前 Cargo 构建面向 PostgreSQL 18，API 位于 `tviews` 模式并依赖 `jsonb_delta`。目录中的数字版本 0.1.0 不代表已经发布稳定版。

### 启用与创建

预加载匹配的库，保留其他条目并重启。安装需要超级用户；缺少预加载或库与目录修订不匹配时，写入和扩展函数会以 `55000` 失败。

```ini
shared_preload_libraries = 'pg_tviews'
```

```sql
CREATE EXTENSION jsonb_delta;
CREATE EXTENSION pg_tviews;
CREATE TABLE tb_user (
    pk_user bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    name text NOT NULL
);
INSERT INTO tb_user (name) VALUES ('Alice'), ('Bob');
CREATE TABLE tv_user AS
SELECT pk_user, id, jsonb_build_object('id', id, 'name', name) AS data
FROM tb_user;
SELECT * FROM tv_user;
SELECT * FROM tviews.pg_tviews_check_health();
```

定义需要实体键与 JSONB 文档，SELECT 中省略显式 UUID id 时会生成确定性的行 ID。维护在 TVIEW 所有者的执行环境中进行。所有者需要源对象权限，写入者需要基础表权限，读取者需要 TVIEW 的 SELECT 权限。`tviews.pg_tviews_create_or_replace` 要求所有权，并将选项视为完整声明。

### 定义与安全

顺序敏感的聚合、LIMIT 及类似表达式需要能唯一确定各行的排序键。易变函数，以及依赖会话身份、权限、统计信息或不支持关系的定义会被拒绝。刷新时重置写入者专属的自定义设置，可通过 TVIEW 的 `settings` 选项固定受支持设置；使用设置决定保留哪些行的定义会被拒绝。

派生表只允许 pg_tviews 写入，外部写入即使由超级用户执行也会被拒绝，但所有者可通过 TRUNCATE 重建。`tv_*` 上的行级安全不能过滤所有者。仅恢复数据时必须排除 TVIEW 表数据，再从源表填充派生表。定义与基础数据需要一起备份。

beta.42 在加锁前检查全量刷新：若写入者不具备所有者权限，且不能写入将被锁定的全部连接或嵌入关系，则以 `42501` 拒绝。健康检查组件 `full_refresh_routes` 列出这些关系。产生重复键的定义统一以 `21000` 失败，此类定义采用重新计算而非补丁更新。

### 并发与监控

写入和维护要求 READ COMMITTED，更强的隔离级别会以 `0A000` 被拒绝。遇到 `40P01` 死锁须重试。提交时仍有待刷新工作会以 `55000` 失败。批量锁升级现按相关列集合进行，全量刷新仍需等待。保留计划采用 LRU 淘汰，按准备时测量限制为 64 MB，PostgreSQL 通用计划另有开销。`tviews.pg_tviews_show_queue()` 提供 `kept_plans` 与 `kept_plan_bytes`。

发生变更后应检查 `tviews.registry` 和健康检查结果。`CALL tviews.pg_tviews_time_boundary()` 按依赖顺序刷新调用者拥有的时间相关 TVIEW。UNLOGGED 存储在崩溃恢复或提升后丢失派生行，且不能在备库使用。`tviews_changes` 变化通知不是持久日志，须监控通知缺口并在需要时使消费者缓存失效。

### 升级到 beta.42

先备份并演练，暂停写入，在替换预加载库之前停止 PostgreSQL，安装匹配文件后重启。SQL 直接升级仅支持前一版本 beta.41，执行 SQL 时须保留完整预发布版本拼写：

```sql
ALTER EXTENSION pg_tviews UPDATE TO '0.1.0-beta.42';
SELECT tviews.pg_tviews_version(), tviews.contract_version();
SELECT * FROM tviews.pg_tviews_check_health() WHERE status <> 'OK';
SELECT schema, name, needs_reregister FROM tviews.registry;
```

升级以各所有者身份重新推导计划和触发器，并保留存储行。无法重新推导的定义会在警告中列出并标记为需要重新注册；超时或取消可能中止升级。恢复写入前，须恢复被替换函数的授权、修复被拒绝的定义并完成重新注册。更早版本需要按官方流程，以依赖顺序使用保存的定义迁移。没有降级脚本，回滚需要匹配旧二进制和恢复到新数据库的已验证备份。
