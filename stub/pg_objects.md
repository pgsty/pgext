## Usage

Sources:

- [README.md](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/README.md)
- [pg_objects.control](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/pg_objects.control)
- [pg_objects--1.0.sql](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/pg_objects--1.0.sql)
- [CHANGELOG.md](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/CHANGELOG.md)
- [demo.sql](https://github.com/Leunami52/pg_objects/blob/2b76732f71de68b160ea99763701c337e3588173/demo.sql)

`pg_objects` 1.0.0 adds row identities, checked references and unique keys across inherited tables on PostgreSQL 16–18. The SQL version is 1.0. Use a superuser for installation and the first class or key definition, which installs database event triggers. Try this in an empty test schema.

```sql
CREATE EXTENSION pg_objects;
CREATE TABLE person (email text);
CREATE TABLE employee (department text) INHERITS (person);
SELECT objects.create_class('person');
SELECT objects.create_key('person', 'email');
INSERT INTO employee (email, department) VALUES ('ann@example.org', 'Sales');
SELECT self, email FROM person;
```

The child row appears in the parent query. Its `self` column has type `objects.ref` and identifies the physical table and row. The key also prevents inserting that email into the parent. Use `objects.reference` to restrict a reference column to a class and its descendants.

Use permanent tables. Dereferencing a table with row security raises an error. The first function call loads the library. Set `session_preload_libraries` to include `pg_objects` for planner rewrites from the first query in new sessions. No server restart is required. After a partial restore that omitted event triggers, run `SELECT objects.install_event_trigger()` as a superuser.
