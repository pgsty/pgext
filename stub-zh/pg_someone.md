## 用法

来源：

- [CHANGELOG.md](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/CHANGELOG.md)
- [README.md](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/README.md)
- [pg_someone.control](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/pg_someone.control)
- [pg_someone--0.1.0--0.2.0.sql](https://api.pgxn.org/src/pg_someone/pg_someone-0.2.0/sql/pg_someone--0.1.0--0.2.0.sql)
- [README.md](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/README.md)
- [pg_someone.control](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/pg_someone.control)
- [sql/pg_someone--0.1.0.sql](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/sql/pg_someone--0.1.0.sql)
- [src/pg_someone.c](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/src/pg_someone.c)
- [src/hooks.c](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/src/hooks.c)
- [src/phantom.c](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/src/phantom.c)
- [LICENSE](https://github.com/VictorNagibator/pg_someone/blob/v0.1.0/LICENSE)

`pg_someone` 0.2.0 是面向 PostgreSQL 14–19 的实验性娱乐扩展。它根据会话状态发出提示、记住回答和已删除的表，还能模拟另一个会话。启用可选的查询改写行为后，不适用于要求查询结果保持原样的应用。

### 启用与交互

钩子必须在会话启动时加载。将库加入已有的预加载列表。共享预加载需要重启服务器，并可启动幽灵后台进程；会话预加载对新会话生效，不启动该进程。

```ini
session_preload_libraries = 'pg_someone'
```

以超级用户在需要的数据库中安装 SQL 对象。扩展使用固定的 `someone` 模式，不可迁移到其他模式。

```sql
CREATE EXTENSION pg_someone;
SET someone.allow_rewrite = off;
SET someone.allow_refusal = off;
SELECT someone.apologize();
SELECT someone.offer('milk');
```

可以在下一条语句的注释中回答问题。`someone.answers` 和 `someone.offerings` 通过行级策略保存各用户的历史；`someone.graves` 为共享记录。这些表会纳入扩展配置转储。

### 配置

`someone.intensity` 的范围为 0 到 3，默认值为 1。`someone.only_interactive` 默认开启，仅对应用名以 `psql` 开头的会话生效。`someone.seed` 默认为 0，表示随机行为；固定种子可用于可复现测试。

`someone.allow_rewrite` 和 `someone.allow_refusal` 默认关闭。开启前者可能缩减顶层 SELECT 的行数限制或增加结果列；开启后者可能拒绝删除或清空扩展关注的表。不要在生产负载中开启这两项。

`someone.phantom` 默认开启，`someone.phantom_database` 默认为 `postgres`；二者均需要重启。后台进程要求共享预加载。它展示的查询和事务状态只是模拟：不实际开启事务或持有快照，但真实的数据库连接可能阻止要求独占访问的数据库操作。目标数据库不存在时会重试并记录错误。

### 运行边界

该进程在活动监控中的后端类型为 `someone`，被终止后会重新启动。分析监控时可过滤该后端类型。普通写操作不会被改写。内部目录操作使用子事务；只读事务只接收提示，不写入历史。仅超级用户可用的测试配置能够强制行为或模拟时钟；非专门测试场景应保持未设置。

### 0.2.0 的变化

`someone.you` 和 `someone.diary` 展示已记录的活动。`someone.goodbye()` 可暂停效果 24 小时。需要保持会话安静或查询行为稳定的工作负载应避开这一实验模块。替换预加载库并重启，再在每个启用扩展的数据库执行 `ALTER EXTENSION pg_someone UPDATE`。
