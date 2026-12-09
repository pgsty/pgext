## Usage

Sources:

- [README.md](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/README.md)
- [osquery_fdw.control](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/02-packer/osquery_fdw/osquery_fdw.control)
- [Cargo.toml](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/02-packer/osquery_fdw/Cargo.toml)
- [02-osquery-fdw.sql](https://github.com/mamonaco1973/aws-postgres-osquery/blob/d59e97101636490ffcf885171a410ec2b37eafc2/02-packer/sql/02-osquery-fdw.sql)

Queries local osqueryd tables through PostgreSQL foreign tables.

### Enable and Use

```sql
CREATE EXTENSION osquery_fdw;
```

Install the matching PostgreSQL 18 build and create the extension as a superuser. Define foreign tables for the intended osquery tables and point the server at the local `osqueryd` Thrift socket. Restrict socket and database access to the roles that need host inventory.
