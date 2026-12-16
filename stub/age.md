## Usage

Sources:

- [PGSTY 1.8.0 RPM for PG18 on EL9](https://repo.pigsty.io/yum/pgsql/el9.x86_64/age_18-1.8.0-2PGSTY.el9.x86_64.rpm)
- [PG18 1.8.0 RC0 control](https://github.com/apache/age/blob/PG18/v1.8.0-rc0/age.control)
- [Apache AGE repository](https://github.com/apache/age)
- [Apache AGE downloads by PostgreSQL version](https://age.apache.org/download/)
- [PG17 v1.7.0 branch](https://github.com/apache/age/tree/PG17/v1.7.0-rc0)
- [PG18 1.8.0 RC0 setup](https://github.com/apache/age/blob/PG18/v1.8.0-rc0/README.md)
- [Azure PostgreSQL 19 extension list](https://learn.microsoft.com/en-us/azure/postgresql/extensions/concepts-extensions-by-engine?pivots=postgresql-19)

Apache AGE brings graph database capabilities to PostgreSQL using the openCypher query language. It enables hybrid querying that combines SQL and Cypher, property indexes on vertices and edges, and the ability to query multiple graphs.

Install `age` once per database as an administrator. The PGSTY package for PostgreSQL 18 uses the 1.8.0 RC0 source. Install it before granting database-level `CREATE` to other roles. An existing `ag_catalog` schema owned by a different role blocks this installation.

```sql
CREATE EXTENSION age;
```

Load the library and set the search path in each new session. With autocommit disabled, commit graph and label creation before using them from another connection.

```sql
LOAD 'age';
SET search_path = ag_catalog, "$user", public;
```

### Graph Operations

Create a graph:

```sql
SELECT create_graph('my_graph');
```

Create vertices:

```sql
SELECT * FROM cypher('my_graph', $$
    CREATE (:Person {name: 'Alice', age: 30})
$$) AS (v agtype);

SELECT * FROM cypher('my_graph', $$
    CREATE (:Person {name: 'Bob', age: 25})
$$) AS (v agtype);
```

Create edges:

```sql
SELECT * FROM cypher('my_graph', $$
    MATCH (a:Person), (b:Person)
    WHERE a.name = 'Alice' AND b.name = 'Bob'
    CREATE (a)-[e:KNOWS {since: 2020}]->(b)
    RETURN e
$$) AS (e agtype);
```

Query the graph:

```sql
SELECT * FROM cypher('my_graph', $$
    MATCH (v)-[r]-(v2)
    RETURN v, r, v2
$$) AS (v agtype, r agtype, v2 agtype);
```

### Cypher Query Features

AGE supports standard Cypher clauses including `MATCH`, `CREATE`, `SET`, `DELETE`, `RETURN`, `WITH`, `WHERE`, `ORDER BY`, `SKIP`, and `LIMIT`. Data is stored using the `agtype` data type, which extends JSON with graph-specific types for vertices, edges, and paths.

Pattern matching with variable-length paths:

```sql
SELECT * FROM cypher('my_graph', $$
    MATCH (a:Person)-[:KNOWS*1..3]->(b:Person)
    RETURN a.name, b.name
$$) AS (source agtype, target agtype);
```

Hybrid SQL/Cypher queries allow joining graph results with relational tables:

```sql
SELECT t.*, c.* FROM my_table t
JOIN cypher('my_graph', $$
    MATCH (n:Person) RETURN n.name, id(n)
$$) AS c(name agtype, id agtype)
ON t.graph_id = c.id;
```

### PostgreSQL Versions and Provider Support

Apache lists AGE releases for PostgreSQL 11–18, with different AGE versions available for different PostgreSQL majors. The combined PGSTY and PGDG package range covers PostgreSQL 15–18.

Azure's PostgreSQL 19 list offers `age` 1.8.1 and requires its library in `shared_preload_libraries`. This establishes Azure-specific PostgreSQL 19 availability, not availability of an upstream or Pigsty package for that major. Use the provider's extension allowlist, preload and restart procedure on Azure. For self-managed PostgreSQL, select the matching upstream branch and package; the session workflow above remains separate.
