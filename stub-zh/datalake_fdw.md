## 用法

来源：

- [README.md](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/README.md)
- [datalake_fdw.control](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/datalake_fdw.control)
- [datalake_fdw--1.0.sql](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/datalake_fdw--1.0.sql)
- [pg_iceberg_extensible.c](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/src/am_iceberg/pg_iceberg_extensible.c)
- [stub_engine.c](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/src/meta/engine_stub/stub_engine.c)
- [iceberg_am_ddl.sql](https://github.com/apache/cloudberry/blob/856a5ca4490681eb54fd920c1d9614cf3655b496/contrib/datalake_fdw/test/automation/sqlrepo/smoke/iceberg_am/sql/iceberg_am_ddl.sql)

`datalake_fdw` 1.0 是 Cloudberry 中面向 Iceberg 表存储的开发原型。它安装 iceberg 表访问方法，以及分开的目录和存储卷外部数据包装器。核对的修订仍使用桩元数据引擎：创建目录绑定并不意味着已经能够访问远程 Iceberg 目录。应将其视为开发预览，而非生产数据湖读取器。

### 启用与对象

使用匹配的 Cloudberry 内核和库。模块明确要求在共享预加载设置中加入 `datalake_fdw` 并重启服务器；尚未证明可以移植到普通 PostgreSQL。

```sql
CREATE EXTENSION datalake_fdw;
SELECT amname FROM pg_am WHERE amname = 'iceberg';
SELECT fdwname FROM pg_foreign_data_wrapper
WHERE fdwname IN ('iceberg_catalog_fdw', 'iceberg_volume_fdw');
```

目录服务器通过 `iceberg_catalog_fdw` 配置目录类型和 URI；存储卷服务器通过 `iceberg_volume_fdw` 配置基础路径。建表使用 `USING iceberg` 及目录、存储卷选项。附带回归示例使用虚构目录端点测试这些 DDL，不代表远程查询已经可用。

### 存储与运行限制

存储卷支持文件或 S3 地址。文件路径必须在每个分片主机上指向同一个共享目录。S3 需要正确编译的 AWS SDK，不包含它的构建会拒绝 S3 地址。凭据依次取自当前用户映射、PUBLIC 映射和主机凭据链。应限制服务器访问与映射权限，不能在表定义中放入凭据。

源码另有独立开发测试模块，它们不是本条目的运行依赖。元数据桩不能加载真实表的元数据。交付实际数据前，应验证后续目录实现、分布式行为、故障恢复以及删除和清除语义。中断的分段上传需要对象存储清理策略。项目代码采用 Apache-2.0。
