## Usage

Sources:

- [Installation and supported use](https://github.com/pgpool/pgpool2/blob/V4_7_4/doc/src/sgml/installation.sgml)
- [SQL control file](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-regclass/pgpool_regclass.control)
- [SQL function in 1.0](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-regclass/pgpool_regclass--1.0.sql)
- [Name resolution](https://github.com/pgpool/pgpool2/blob/V4_7_4/src/sql/pgpool-regclass/pgpool-regclass.c)
- [Pgpool-II 4.7.4 release notes](https://github.com/pgpool/pgpool2/blob/V4_7_4/doc/src/sgml/release-4.7.sgml)

`pgpool_regclass` resolves relation names for legacy Pgpool-II backends. Pgpool-II recommends it for PostgreSQL 8.0–9.3 when schemas can contain relations with the same name. PostgreSQL 9.4 and later provide `to_regclass` in core.

### Current PostgreSQL versions

```sql
SELECT pg_catalog.to_regclass('pg_catalog.pg_class');
```

The built-in function returns SQL NULL for a missing relation. The Pgpool-II 4.7.4 release fixes compilation of the optional helper on PostgreSQL 19. Its SQL version remains 1.0.

### Legacy helper

On backends that support `CREATE EXTENSION` and need the helper, a superuser installs it in each database accessed through Pgpool-II. Installing it in `template1` also makes it available to databases subsequently created from that template.

```sql
CREATE EXTENSION pgpool_regclass;
SELECT pg_catalog.pgpool_regclass('pg_catalog.pg_class');
```

The function takes a relation name of type `cstring` and returns an `oid`. A missing relation or schema returns the invalid OID (zero). A schema-qualified name selects the intended relation regardless of the search path.
