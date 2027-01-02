## Usage

Sources:

- [README.md](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/README.md)
- [pg_flatjoin.control](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/pg_flatjoin.control)
- [Cargo.toml](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/Cargo.toml)
- [src/lib.rs](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/src/lib.rs)
- [src/analyze.rs](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/src/analyze.rs)
- [src/sqlgen.rs](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/src/sqlgen.rs)
- [CHANGELOG.md](https://github.com/paymaan73/pg_flatjoin/blob/87ef1036b770c7383289fd451685771b7e8f0de4/CHANGELOG.md)

`pg_flatjoin` uses statement triggers to keep the result of a two-table join in an ordinary table within the writing transaction. An index on that table can span values from both inputs. The 0.1.0 source is unreleased and targets PostgreSQL 15–17. Install it as a superuser in a test database. No preload is required.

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

Use two ordinary tables with single-column primary keys and one many-to-one equality. Filter the result when reading. Keep the foreign key to prevent missed matches under concurrent inserts. Write only to the base tables.

The caller needs permission to create objects in the target schema and `flatjoin` and to create triggers on both inputs. Triggers run with the writer's rights, including the required write privileges on the result table. A dimension update can rewrite many rows. Changes to referenced dimension columns are refused under `REPEATABLE READ`. Schedule `flatjoin.refresh()` carefully because it blocks writers on the inputs and readers of the result.
