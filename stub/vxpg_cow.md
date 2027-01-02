## Usage

Sources:

- [README.md](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/README.md)
- [extensions/vxpg_cow/vxpg_cow.control](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/vxpg_cow.control)
- [extensions/vxpg_cow/vxpg_cow--0.1.sql](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/vxpg_cow--0.1.sql)
- [extensions/vxpg_cow/00-vxpg-cow.sh](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/00-vxpg-cow.sh)
- [extensions/vxpg_cow/vxpg_cow.c](https://github.com/gifarz/vxpg/blob/788f64c9e04dabe4d77219be9d8d1a9ac6ec2e8c/extensions/vxpg_cow/vxpg_cow.c)

`vxpg_cow` is the native PostgreSQL 17 module in the Virtax microVM workflow. It prepares shared pages for copy-on-write forks. Use the matching guest image or install the module from `extensions/vxpg_cow`. Append `vxpg_cow` to `shared_preload_libraries` and restart so the postmaster registers its hooks. In a test guest, run the following as a superuser.

```sql
CREATE EXTENSION IF NOT EXISTS vxpg_cow;
SELECT vxpg_cow_stats();
```

Release 1.7.0 of the host project ships SQL version 0.1. The statistics function reads the current fork state. Keep page preparation and fork coordination under the guest workflow. Use an isolated test environment before introducing any changes to a running database.
