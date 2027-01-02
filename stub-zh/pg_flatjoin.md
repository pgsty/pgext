## 用法

来源：

- [README.md](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/README.md)
- [pg_flatjoin.control](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/pg_flatjoin.control)
- [Cargo.toml](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/Cargo.toml)
- [src/lib.rs](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/src/lib.rs)
- [src/analyze.rs](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/src/analyze.rs)
- [src/sqlgen.rs](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/src/sqlgen.rs)
- [CHANGELOG.md](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/CHANGELOG.md)

`pg_flatjoin` 使用语句级触发器，在写入事务中把两表连接结果同步到一张普通表。这张表上的索引可以覆盖来自两侧的列。0.1.0 源码尚未正式发布，面向 PostgreSQL 15–17。请在测试数据库中以超级用户安装，无需预加载。

```sql
CREATE EXTENSION pg_flatjoin;
CREATE TABLE customers (id integer PRIMARY KEY, country text);
CREATE TABLE orders (id integer PRIMARY KEY,
                     customer_id integer REFERENCES customers(id), total numeric);
SELECT flatjoin.create('orders_flat', $$
  SELECT o.id AS order_id, o.total, c.country
  FROM orders o INNER JOIN customers c ON o.customer_id = c.id
$$);
CREATE INDEX orders_flat_lookup ON orders_flat (country, total);
INSERT INTO customers VALUES (1, 'DE');
INSERT INTO orders VALUES (7, 1, 25);
SELECT * FROM orders_flat WHERE country = 'DE';
SELECT * FROM flatjoin.check('orders_flat');
```

两个输入都须为有单列主键的普通表，连接条件是单个多对一等值条件。在读取结果时再过滤。保留外键以免并发插入时漏掉匹配行。只向源表写入数据。

调用者需要在目标模式和 `flatjoin` 中创建对象的权限，以及在两个源表上创建触发器的权限。触发器以写入者身份运行，写入者也须有结果表所需的写权限。更新维度行可能改写大量结果行。`REPEATABLE READ` 下不允许修改被引用的维度列。`flatjoin.refresh()` 会阻塞源表写入和结果表读取，应妥善安排刷新时间。
