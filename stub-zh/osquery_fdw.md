## 用法

来源：

- [README.md](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/README.md)
- [osquery_fdw.control](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/02-packer/osquery_fdw/osquery_fdw.control)
- [Cargo.toml](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/02-packer/osquery_fdw/Cargo.toml)
- [02-osquery-fdw.sql](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/02-packer/sql/02-osquery-fdw.sql)

通过 PostgreSQL 外部表查询本机 osqueryd 的虚拟表。

### 启用与使用

```sql
CREATE EXTENSION osquery_fdw;
```

安装匹配的 PostgreSQL 18 构建，并以超级用户创建扩展。为需要查询的 osquery 表定义外部表，让外部服务器使用本机 `osqueryd` 的 Thrift 套接字。仅向需要读取主机清单的角色授予套接字与数据库访问权限。
