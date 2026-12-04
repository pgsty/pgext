## 用法

来源：


- [README.md](https://github.com/supatype/postgres/blob/v17.2.18/extensions/supatype_mask/README.md)
- [LICENSE](https://github.com/supatype/postgres/blob/v17.2.18/extensions/supatype_mask/LICENSE)
- [supatype_mask.control](https://github.com/supatype/postgres/blob/v17.2.18/extensions/supatype_mask/supatype_mask.control)
- [supatype_mask--1.0.sql](https://github.com/supatype/postgres/blob/v17.2.18/extensions/supatype_mask/supatype_mask--1.0.sql)
- [src/supatype_mask.c](https://github.com/supatype/postgres/blob/v17.2.18/extensions/supatype_mask/src/supatype_mask.c)
- [src/mask_rewrite.c](https://github.com/supatype/postgres/blob/v17.2.18/extensions/supatype_mask/src/mask_rewrite.c)

`supatype_mask` 1.0 在 PostgreSQL 17 规划器中实现列屏蔽与条件写入拒绝。安全标签指定 SQL 谓词；普通读取中的不可见值变为 NULL，部分操作则拒绝访问。它是普通授权与行级安全的补充，不能替代二者。

### 启用并标记列

将 `supatype_mask` 加入 `shared_preload_libraries` 并重启 PostgreSQL，再由超级用户在固定模式中创建扩展。预加载注册钩子与标签提供者，SQL 扩展提供拒绝函数；完整行为需要二者同时存在。

```sql
CREATE EXTENSION supatype_mask;
CREATE TABLE public.staff (id bigint PRIMARY KEY, salary numeric);
CREATE FUNCTION public.may_read_salary(public.staff) RETURNS boolean
  LANGUAGE sql STABLE AS $$ SELECT current_user IN ('payroll_reader', 'payroll_editor') $$;
CREATE FUNCTION public.may_write_salary(public.staff) RETURNS boolean
  LANGUAGE sql STABLE AS $$ SELECT current_user = 'payroll_editor' $$;
SECURITY LABEL FOR supatype ON COLUMN public.staff.salary
  IS 'MASK READ public.may_read_salary WRITE public.may_write_salary';
```

测试前需另外创建并授权示例角色，使用非豁免角色验证。谓词接受表的复合行并返回布尔值。STABLE 的无参谓词可表达仅取决于会话的条件，并在每次扫描中求值一次；若两种重载均存在，优先选择接受行的版本。IMMUTABLE 谓词被拒绝。

### 读写语义

普通读取、查询条件、排序及整行值都会经过重写。聚合直接使用不可见列时会失败，而不是静默返回不完整结果；子查询自身已屏蔽的输出仍按屏蔽结果处理。UPDATE 在调用者不可读时保留旧值，在可读但不可写时拒绝修改，授权写入则被接受。INSERT 按实际存储的行求值，并按文档规则允许省略值或默认值。受影响表的 `COPY FROM` 与 `MERGE` 被拒绝，`COPY TO` 会被重写。

### 管理与边界

`supatype_mask.enabled` 默认开启，`supatype_mask.exempt_roles` 默认为 `service_role`；二者均为重载配置。超级用户与列出的当前有效角色绕过屏蔽。删除 SQL 扩展不会卸载钩子或删除标签：读取仍被屏蔽，但被拒绝的写入会报告缺少拒绝函数。仅移除预加载则使 SQL 扩展失去执行屏蔽的钩子。

格式错误或不可用的谓词会采取关闭访问的处理并给出警告。逻辑复制不属于查询重写范围，通过谓词输入触发错误进行推断也是文档列出的限制。特权用户仍可修改配置、标签和代码；该扩展不能防范数据库管理员。实现依赖 PostgreSQL 17 的规划器结构，不应据此推断其他大版本可用。
