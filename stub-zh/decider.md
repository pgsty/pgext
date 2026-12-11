## 用法

来源：

- [databases/pg-decider/README.md](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/README.md)
- [databases/pg-decider/decider.control](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/decider.control)
- [databases/pg-decider/LICENSE](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/LICENSE)
- [databases/pg-decider/sql/decider--0.1.0.sql](https://github.com/aws-samples/sample-apj-sup-sa/blob/09092d3f9e6ab78cde546e8669a08ddc0d996104/databases/pg-decider/sql/decider--0.1.0.sql)

`decider` 0.1.0 将行或列值发送给外部 Strands Decider 服务，执行真假、选项及评分判断。它是面向可信开发环境的示例代码，使用不受信任的 PL/Python，以数据库服务器的操作系统权限运行。

### 启用与查询

使用 PostgreSQL 14–17、`plpython3u` 及单独运行的服务。由超级用户安装固定的 `decider` 模式。默认端点是数据库服务器本机回环地址，由超级用户在 `decider.decider_config` 中修改。

```sql
CREATE EXTENSION decider CASCADE;
SELECT decider.decider_health();
SELECT decider.decide('My payouts have failed for three days'::text,
                      'This conveys urgency');
```

`decide_prob` 返回概率，`decide_choice` 选择选项，`decide_score` 返回序数期望评分。`decide_eval` 返回 JSONB，`decide_ask` 对一行发送多个问题。优先只传入必要列，减少数据暴露。

### 权限与运行边界

应用角色必须获授 `decider._decider(text,text,text)` 和 `decider._decider_endpoint()` 的执行权限，诊断辅助函数也限制执行。令牌来自服务器进程环境变量 `DECIDER_API_KEY`；使用令牌访问非回环端点时必须使用 HTTPS。

`decider.timeout`、`decider.retries`、`decider.cache`、`decider.max_rows_per_statement` 和 `decider.truncation` 控制请求及限制。结果依赖模型。请求会离开数据库，事务回滚不能撤销已完成的外部调用；服务默认不启用认证。扩展无需预加载。
