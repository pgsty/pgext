## 用法

来源：

- [README.md](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/README.md)
- [Cargo.toml](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/Cargo.toml)
- [pg_casbin.control](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/pg_casbin.control)
- [src/lib.rs](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/src/lib.rs)
- [src/sql/bootstrap.sql](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/src/sql/bootstrap.sql)
- [src/sql/finalize.sql](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/src/sql/finalize.sql)
- [docs/usage.md](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/docs/usage.md)
- [docs/logical_replication.md](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/docs/logical_replication.md)
- [docs/migrate_0_3_to_0_4.md](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/docs/migrate_0_3_to_0_4.md)
- [LICENSE](https://github.com/relytcloud/pg_casbin/blob/01114bc50eddb0673894daccb6d738cf830ef879/LICENSE)

`pg_casbin` 在 PostgreSQL 17 和 18 内提供兼容 Casbin 的授权检查。审阅的源码修订声明版本为 0.5.0，未发现已发布的 GitHub Release。它将受支持的模型匹配表达式编译为查询策略表和角色表的 SQL，并可将授权检查与查询中的其他过滤条件合并规划。

### 启用与基本模型

在会话启动时预加载该库，同时保留已有条目。会话预加载需要建立新连接；也可以使用需要重启服务器的共享预加载。安装扩展需要超级用户，固定模式为 `pgcasbin`。

```ini
session_preload_libraries = 'pg_casbin'
```

```sql
CREATE EXTENSION pg_casbin;
SELECT pgcasbin.create_model($$
[request_definition]
r = sub, obj, act
[policy_definition]
p = sub, obj, act
[role_definition]
g = _, _
[policy_effect]
e = some(where (p.eft == allow))
[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
$$, 'docs');
INSERT INTO pgcasbin.rule_docs__p (sub, obj, act)
VALUES ('reader', 'doc1', 'read');
INSERT INTO pgcasbin.rule_docs__g (member, role)
VALUES ('alice', 'reader');
SELECT pgcasbin.enforce(ARRAY['alice', 'doc1', 'read'], 'docs');
```

请求采用文本数组，字段顺序与模型定义一致。将检查放入 WHERE 或 JOIN 条件；扩展不会自动保护所有表，也不会认证传入的主体身份。模型与上下文参数为字面量时可由规划器内联。不支持的模型语法会报错：不支持通用 ABAC 属性访问、动态求值、自定义函数和条件角色关联。

### 权限与规则维护

集群级角色 `pgcasbin_reader`、`pgcasbin_writer` 和 `pgcasbin_admin` 分别拥有读取规则表及派生表、进一步修改规则、进一步管理模型的权限。后一个角色继承前一个角色的权限。所有用户均可调用 `pgcasbin.enforce`；检查以扩展所有者身份读取策略。规则表上的行级策略限制写入，不限制授权检查能看到的规则。

规则表支持普通 INSERT、UPDATE、DELETE、COPY 和 TRUNCATE。语句级触发器在同一事务中维护派生的角色闭包。不要直接编辑派生表。批量语句可以减少逐条语句的维护开销；大量导入后应分析规则表。变更通过 `casbin_policy` 通道发出通知。

`pgcasbin.model_cache_size` 默认为 64。`pgcasbin.candidate_limit` 默认为 1000，设为零会关闭候选枚举。`pgcasbin.cache_ivm_plans` 默认关闭；开启后会在会话内缓存维护计划。可通过 `pgcasbin.guide()` 和 `pgcasbin.guides()` 查看已安装版本的参考文档。

### 恢复、升级与复制

恢复转储后，对每个模型运行 `pgcasbin.refresh_model`，重建视图、建议索引、角色闭包及扩展依赖关系，保留规则。由 0.3 升至 0.4 时，适配器写入函数被普通规则表 SQL 取代，升级前需要检查授权和字段名。

逻辑复制订阅端要求相同的扩展版本及预加载配置。先复制模型，再复制规则表；新增模型产生新表后需要刷新订阅，并且只能在主库写入。所有模型表完成同步前，订阅端的授权结果可能不同。删除扩展不会删除共享的集群角色。
