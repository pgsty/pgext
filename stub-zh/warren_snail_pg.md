## 用法

来源：

- [README.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/README.md)
- [warren_snail_pg.control](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/warren_snail_pg.control)
- [lib.rs](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/src/lib.rs)
- [CHANGELOG.md](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/CHANGELOG.md)
- [Cargo.toml](https://github.com/soulstompp/warren-surveyor/blob/0be6d839133b3c7d608f6937667e5e99a36a85a2/warren-snail-pg/Cargo.toml)

`warren_snail_pg` 让 Linux 上的 PostgreSQL 16–19 直接查询 Warren Snail 文件。请使用服务器可读的可信文件。创建扩展需要超级用户，指定文件需要超级用户或 `pg_read_server_files` 权限。示例假设已有商店文件，使用 PostgreSQL 内置类型且含订单表。

```sql
CREATE EXTENSION warren_snail_pg;
CREATE SERVER shop FOREIGN DATA WRAPPER warren_snail
  OPTIONS (file '/srv/snails/shop.snail');
CREATE SCHEMA shop;
IMPORT FOREIGN SCHEMA shop FROM SERVER shop INTO shop;
SELECT order_id, total FROM shop.orders LIMIT 5;
```

如果文件包含自定义对象，先检查 `warren_snail_types` 和 `warren_snail_functions` 返回的语句，按此顺序应用后再导入。读取无需预加载。写入前须将 `warren_snail_pg` 加入 `shared_preload_libraries` 并重启。只要恢复过程中仍可能重放该扩展的 WAL 记录，就必须保留预加载配置。各备库也需在相同路径保留对应文件。
