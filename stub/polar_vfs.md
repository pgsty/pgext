## Usage

Sources:

- [Official upstream README](https://github.com/polardb/polardb-for-postgresql/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/README.md)
- [Official extension control file (polar_vfs.control)](https://github.com/polardb/polardb-for-postgresql/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/src/polar_vfs/polar_vfs.control)
- [Official extension SQL (polar_vfs--1.0.sql)](https://github.com/polardb/polardb-for-postgresql/blob/479fdbb0983a8a53bc6c63247d6dfd266c9794db/src/polar_vfs/polar_vfs--1.0.sql)

`polar_vfs` — A cloud-native database based on PostgreSQL developed by Alibaba Cloud. Use it when an application needs this specific database capability. Use the pinned upstream revision linked above as the API boundary and test it on the target PostgreSQL build.

Pigsty ships `polar_vfs` 1.0 inside `polardb-17`. Include `polar_vfs` in `shared_preload_libraries` and restart the server to activate the storage hooks.

### Core Workflow

```sql
CREATE EXTENSION polar_vfs;
```

Install the extension in the intended database, run the smallest upstream example above when available, and verify the installed version and returned values before integrating it into application SQL.

### Important Objects

- `polar_libpfs_version()` is an extension function and returns `text`.
- `polar_vfs_disk_expansion(text)` is an extension function.
- `polar_vfs_mem_status()` is an extension function and returns `setof`.
- `mm_type` is an extension-defined type.

### Requirements and Caveats

- The reviewed control file declares default version `1.0`.
- The control file marks the extension as relocatable.
- The control file marks the extension as trusted.
- Confirm privileges, supported PostgreSQL versions, upgrade behavior, and failure cases against the pinned source before production use.
