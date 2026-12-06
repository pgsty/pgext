## Usage

Sources:

- [Installation](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-cms/docs/open-source/pgml/developers/installation.md)
- [Training](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-cms/docs/open-source/pgml/api/pgml.train.md)
- [SQL functions](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-extension/src/api.rs)
- [Extension control file](https://github.com/postgresml/postgresml/blob/v2.10.0/pgml-extension/pgml.control)
- [Pigsty cluster configuration (English)](https://pigsty.io/docs/pgsql/admin/patroni/#edit-config)
- [Pigsty cluster configuration (Chinese)](https://pigsty.cc/docs/pgsql/admin/patroni/#修改配置)

### Enable the extension

Install `pgml` and its Python dependencies on every database node that can serve queries. In a Patroni cluster, use `patronictl` to append the library to `shared_preload_libraries` and set `pgml.venv` to the absolute path of the Python environment. Keep the other libraries already configured on the cluster.

```yaml
shared_preload_libraries: 'pg_stat_statements,pgml'
pgml.venv: '/data/pgml'
```

Restart PostgreSQL to load the library. Enable the extension in each database that will use it and check the loaded version.

```sql
CREATE EXTENSION pgml;
SELECT pgml.version();
```

### Train a classifier

In PostgresML 2.10.0, the bundled digits dataset supplies the training examples and their target labels. The first call to `pgml.train` creates a project and a snapshot of the training relation.

```sql
SELECT * FROM pgml.load_dataset('digits');
SELECT * FROM pgml.train(
    project_name  => 'digit_classifier',
    task          => 'classification',
    relation_name => 'pgml.digits',
    y_column_name => 'target'
);
```
