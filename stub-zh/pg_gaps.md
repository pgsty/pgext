## 用法

来源：

- [pg_gaps--0.2.0--0.2.1.sql](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/pg_gaps--0.2.0--0.2.1.sql)
- [CHANGELOG.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/CHANGELOG.md)
- [pg_gaps--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.0/pg_gaps--0.1.0--0.2.0.sql)
- [README.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/README.md)


- [pg_gaps.control](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/pg_gaps.control)
- [pg_gaps--0.2.0.sql](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.0/pg_gaps--0.2.0.sql)
- [ROADMAP.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/ROADMAP.md)
- [doc/DESIGN.md](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/doc/DESIGN.md)
- [LICENSE](https://api.pgxn.org/src/pg_gaps/pg_gaps-0.2.1/LICENSE)

`pg_gaps` 是面向关系数据缺失值的实验性贝叶斯模型扩展。0.2.1 包含模型目录、精确推断、可选采样和条件概率学习。control、安装 SQL 与变更日志均标为 0.2.1，README 的状态标题仍停留在 0.1.0。它面向 PostgreSQL 17–19，安装在固定的 `gaps` 模式中。

### 定义简单模型

以超级用户创建扩展。模型函数使用调用者的表权限，目录表按角色实施行级安全控制。

```sql
CREATE EXTENSION pg_gaps;
CREATE TABLE observations (id integer PRIMARY KEY, state text);
INSERT INTO observations VALUES (1, 'yes'), (2, NULL);
SELECT gaps.create_model('example');
SELECT gaps.declare_attribute(
  'example', 'observations', 'state', ARRAY['yes', 'no']);
SELECT gaps.add_stripe('example', 'state', 'observations', 'state');
SELECT gaps.add_factor(
  'example', 'prior', 'state', ARRAY[]::text[], ARRAY[0.6,0.4]::float8[]);
SELECT * FROM gaps.validate('example');
SELECT * FROM gaps.marginals('example');
SELECT * FROM gaps.impute('example');
```

声明的属性有有限取值域，实体键默认为表主键。条带表示一组随机变量，因子关联条件概率表，父映射连接相关实体。`gaps.set_cpt()` 替换因子概率，`gaps.learn_cpts()` 根据完整观测估计概率，并可使用加性平滑。

### 理解结果

`gaps.marginals()` 返回每个缺失值的分布。同一连通分量内的变量可能相关，因此不能通过相乘边缘概率得到联合分布。对于精确计算的分量，`gaps.impute()` 返回联合概率最大的赋值；使用采样时，它返回逐变量的边缘最优选择，不保证联合最优，联合概率字段为 NULL。

推断默认执行精确计算，超过资源边界时报告错误。将 `gaps.samples` 设置为正数，可对超出边界的分量启用采样；采样链之间一致并不能证明结果正确。`gaps.max_factor_cells` 和 `gaps.max_total_cells` 限制推断内存分配。

### 边界

目录表及其序列已登记到备份恢复机制中。读取数据遵循调用者权限；学得的概率对获准读取模型的角色可见，因此应将模型视为可能泄露训练观测信息的数据。

模式变更可能破坏模型假设，受会话设置影响的常量输入仍是待解决事项。验证采取保守策略，结构证明失败不一定意味着实际展开后的模型无效。推断会创建临时表，不能在热备库运行。应保留模型备份，并在隔离数据库中测试升级。

### 学习与 0.2.0 升级

计数学习使用 Dirichlet 平滑，或 `gaps.set_prior` 设置的逐单元先验；`method => 'em'` 还能从缺失观测中学习。`gaps.set_frozen` 保留指定 CPT；组合模型通过 `gaps.add_member` 对整个网络联合推断，尚不学习 logistic 或 noisy-OR 的参数。EM 的 `tol` 现在表示 CPT 概率误差的绝对估计，不再表示目标值的相对变化。默认值为 1e-6，`max_iterations` 默认为 500，新增 `last_change` 输出以 nat 为单位报告目标值变化。

所附升级脚本兼容已发布的 0.1.0 及更早的 d35680c 目录。安装匹配库并关闭所有旧后端（包括连接池），从新连接执行升级。依赖已变更签名或返回列的视图、函数会阻止原子升级。应保存定义，有计划地删除并重建依赖对象，并审查新的返回列；不要用 CASCADE 绕过依赖检查。

```sql
ALTER EXTENSION pg_gaps UPDATE TO '0.2.0';
```

模型数据会保留。已有表级 REVOKE 不变，但重建的函数恢复 PUBLIC EXECUTE，须重新应用限制。从 d35680c 升级还会创建带默认授权的 `gaps.model_member`，可能需要收紧权限。完成升级前，新库会拒绝通过旧 SQL 执行不兼容的 C 操作。

### 0.2.1 的采样变化

即使 `gaps.samples` 很小，每条 Gibbs 链也会丢弃至少前 1,000 轮采样。安装新库后重连或重启，再在各库执行 `ALTER EXTENSION pg_gaps UPDATE`。此操作保留已有模型，并使目录版本与动态库一致。
