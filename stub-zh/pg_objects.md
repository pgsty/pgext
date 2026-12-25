## 用法

来源：

- [README.md](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/README.md)
- [pg_objects.control](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/pg_objects.control)
- [pg_objects--1.0.sql](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/pg_objects--1.0.sql)
- [CHANGELOG.md](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/CHANGELOG.md)
- [demo.sql](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/demo.sql)

`pg_objects` 1.0.0 支持 PostgreSQL 16–18，为继承表提供行标识、引用检查和跨表唯一键。SQL 版本为 1.0。安装扩展及首次定义类或键时需要超级用户权限，首次定义会在数据库中安装事件触发器。可在空的测试模式中试用。

```sql
CREATE EXTENSION pg_objects;
CREATE TABLE person (email text);
CREATE TABLE employee (department text) INHERITS (person);
SELECT objects.create_class('person');
SELECT objects.create_key('person', 'email');
INSERT INTO employee (email, department) VALUES ('ann@example.org', 'Sales');
SELECT self, email FROM person;
```

查询父表可以看到子表中的行。`self` 列的类型为 `objects.ref`，标识实际存储该行的表和行号。此时不能再向父表插入相同的邮箱。用 `objects.reference` 可将引用列的目标限定为某个类及其子类。

请使用永久表。解引用启用行级安全的表会报错。首次调用函数时自动加载库。如需从新会话的第一条查询开始改写计划，将 `pg_objects` 加入 `session_preload_libraries`，无需重启服务器。若部分恢复时遗漏了事件触发器，以超级用户执行 `SELECT objects.install_event_trigger()`。
