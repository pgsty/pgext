## 用法

来源：

- [安装](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-cms/docs/open-source/pgml/developers/installation.md)
- [模型训练](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-cms/docs/open-source/pgml/api/pgml.train.md)
- [SQL 函数](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-extension/src/api.rs)
- [扩展控制文件](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-extension/pgml.control)
- [Pigsty 集群配置（英文）](https://pigsty.io/docs/pgsql/admin/patroni/#edit-config)
- [Pigsty 集群配置（中文）](https://pigsty.cc/docs/pgsql/admin/patroni/#修改配置)

### 启用扩展

在每个可能承载查询的数据库节点上安装 `pgml` 及其 Python 依赖。在 Patroni 集群中，用 `patronictl` 将该库追加到 `shared_preload_libraries`，并将 `pgml.venv` 设为 Python 虚拟环境的绝对路径。保留集群已有的其他预加载库。

```yaml
shared_preload_libraries: 'pg_stat_statements,pgml'
pgml.venv: '/data/pgml'
```

重启 PostgreSQL 以加载动态库。在每个需要使用该扩展的数据库中启用扩展，并检查已加载的版本。

```sql
CREATE EXTENSION pgml;
SELECT pgml.version();
```

### 训练分类模型

PostgresML 2.10.0 自带手写数字数据集，包含训练样本和目标标签。首次调用 `pgml.train` 会创建项目，并为训练表建立快照。

```sql
SELECT * FROM pgml.load_dataset('digits');
SELECT * FROM pgml.train(
    project_name  => 'digit_classifier',
    task          => 'classification',
    relation_name => 'pgml.digits',
    y_column_name => 'target'
);
```
