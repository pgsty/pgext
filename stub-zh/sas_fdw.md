## 用法

来源：

- [README.md](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/README.md)
- [sas_fdw.control](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/sas_fdw.control)
- [sas_fdw--1.0.sql](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/sas_fdw--1.0.sql)
- [Makefile](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/Makefile)
- [sas_fdw.c](https://github.com/mamonaco1973/gcp-postgres-duckdb/blob/edd242e2edead05ddd89f077dcc431a89b3c9cd7/sas_fdw/src/sas_fdw.c)

`sas_fdw` 1.0 将本机 SAS 数据集暴露为只读外部表。它通过 ReadStat 解析 `.sas7bdat` 和只含一个数据集的 `.xpt` 文件。上游示例环境使用 PostgreSQL 18。

### 导入目录

```sql
CREATE EXTENSION sas_fdw;
CREATE SCHEMA sas_data;
CREATE SERVER sas_files FOREIGN DATA WRAPPER sas_fdw
  OPTIONS (directory '/data/sas7bdat');
IMPORT FOREIGN SCHEMA sas FROM SERVER sas_files INTO sas_data;
```

### 文件、类型与权限

安装匹配的共享库后，以超级用户安装扩展。上游未要求共享预加载。`IMPORT FOREIGN SCHEMA` 为每个可读取文件创建一张表，不支持的文件会被跳过并报告警告。查询导入的表需要常规 `SELECT` 权限。设置 `directory` 或 `filename` 需要超级用户或 `pg_read_server_files`，数据库服务进程也需要文件读取权限。

SAS 格式决定转换后的日期、时间戳、时间间隔、数值或文本类型。特殊缺失值会转换为 `NULL`。传输文件没有预存的行数，因此计数时需要解析数据。查询期间应保持输入文件稳定。
