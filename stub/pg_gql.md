## Usage

Sources:

- [README.md](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/README.md)
- [pg_gql.control](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/pg_gql.control)
- [pg_gql--0.1.0.sql](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/sql/pg_gql--0.1.0.sql)
- [LICENSE](https://github.com/rioriost/pggql/blob/3f02ed2dedfa470fad615d978944b616a1cc7363/LICENSE)

`pg_gql` provides property graphs and GQL queries inside PostgreSQL 18 and 19. The reviewed distribution is pggql-1.0.0-rc1, a preview; its actual SQL/control version is 0.1.0. It installs native graph storage and entry points in the fixed `gql` schema.

### Create and Query a Graph

Create the extension as a superuser before granting database-level CREATE access to untrusted roles. No session LOAD or shared preload is required for the documented workflow.

```sql
CREATE EXTENSION pg_gql;
SELECT gql.version();
SELECT gql.execute_ddl('CREATE PROPERTY GRAPH social ANY');
SELECT * FROM gql.execute('social', $$
  INSERT (p:Person {name: 'Alice'}) RETURN p.name AS name
$$) AS t(name text);
SELECT * FROM gql.query('social', $$
  MATCH (p:Person) RETURN p.name AS name
$$) AS t(name text);
```

Use SQL parameters through the optional JSONB argument to `gql.query` and `gql.execute`. Declare the returned record columns and types. Writes participate in the surrounding transaction; applications with autocommit disabled must commit successful graph changes.

### Interfaces and Limits

`gql.execute_ddl` manages graph definitions; `gql.query` reads and `gql.execute` mutates graphs. `gql.request` executes a GQL request program, and `gql.compile` returns a plan description. `gql.create_graph`, `gql.drop_graph` and `gql.compact` manage graph lifecycle and adjacency storage. The scalar `gql.graphid` identifies elements; node, edge and path values have their own SQL types.

Open graphs accept varying labels and properties; closed graph definitions declare node/edge types. Traversal and mutation use caller privileges and the backing tables' access controls. Validate application role policies, bounded traversal settings and transaction behavior against this preview before production use. The extension cannot be relocated; project-owned code uses MIT, with retained PostgreSQL notices for adapted components.
