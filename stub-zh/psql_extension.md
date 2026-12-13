## 用法

来源：

- [README.md](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/README.md)
- [psql_extension.control](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/psql_extension.control)
- [psql_extension--1.0.sql](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/psql_extension--1.0.sql)
- [psql_extension.c](https://github.com/osome-iu/simsom-ngen/blob/51f96f0c40374a71f1e479288a0db450af231348/analyses/research/psql_extension/psql_extension.c)

`psql_extension` 1.0 是管理具名模拟时钟的研究原型。它将逻辑毫秒计数器保存在表中，每次按高斯分布采样步长，并限制为正的最小值。上游明确提醒该原型未经生产验证，也没有给出支持的 PostgreSQL 主版本范围。

### 核心工作流

安装编译后的库与 SQL 文件，再由特权角色创建扩展。实际 SQL 参数名带有 p_ 前缀；使用位置参数可以避开上游 README 示例中的参数名不一致。

```sql
CREATE EXTENSION psql_extension;
SELECT sim_clock_create('simulation', 0, 250, 40, 1);
SELECT sim_clock_nextval('simulation');
SELECT sim_clock_peek('simulation');
SELECT sim_clock_set_distribution('simulation', 100, 10, 1);
```

`psql_normal_step` 是本机随机步长函数。`psql_extension_clocks` 保存计数器和分布设置。每次推进都在当前事务中更新一行，回滚会撤销推进，同一时钟的并发调用也会争用该行。这些值是模拟时标，不是墙上时间，也不具有 PostgreSQL 序列语义。

### 限制

搜索路径应仅使用可信 schema，并明确检查表和函数授权；SQL 包装函数使用未限定的对象名及调用者权限。随机生成器不适合密码学用途。最小值截断会改变分布下尾，极端值可能使计数器溢出。安装 SQL 没有将时钟表标记为转储用扩展配置；实验需要保留状态时，应明确备份和恢复表内容。源码声明 CC-BY-NC-4.0，分享原型时应核对原始条款。
