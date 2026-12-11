## Usage

Sources:

- [2.0.4 extension README](https://github.com/monumental-archive/edtf/blob/v2.0.4/crates/edtf-postgres/README.md)
- [2.0.4 control](https://github.com/monumental-archive/edtf/blob/v2.0.4/crates/edtf-postgres/edtf_postgres.control)
- [Upstream SQL upgrade scripts](https://github.com/monumental-archive/edtf/tree/v2.0.4/crates/edtf-postgres/sql)
- [2.0.4 changelog](https://github.com/monumental-archive/edtf/blob/v2.0.4/CHANGELOG.md)

`edtf_postgres` 2.0.4 validates and normalizes Extended Date/Time Format expressions, calculates date bounds and compares temporal relations for ISO 8601-2:2019 Annex A.

### Enable and Query

Release 2.0.4 supports PostgreSQL 15–19. The extension is trusted and relocatable: a role with database `CREATE` privilege can install it. No preload is required.

```sql
CREATE EXTENSION edtf_postgres;
SELECT edtf_valid('1985-04-12');
SELECT edtf_level('1985-04-12/..');
SELECT edtf_canonical('1985-04-12');
SELECT edtf_min('1985-04'), edtf_max('1985-04');
SELECT edtf_relation('1985', '1986');
```

The SQL interface operates on text and derived dates. It does not introduce a stored EDTF base type. Preserve the original input when qualifiers or uncertainty matter, and use derived bounds only for the intended query semantics.

### Version 2.0 Boundaries

Version 1.3.5 is the final release with PostgreSQL 14 support. In 2.0.0, `edtf_min` and `edtf_max` return negative or positive infinity for bounds outside PostgreSQL's finite date range, replacing the earlier NULL result. Bounds in years at or before zero are corrected. Review application predicates and any stored derived values when adopting the release.

Y-prefixed years with 19 or more digits are rejected. Normalization and interpretation of ambiguous ranges also change in this major release; revalidate representative historical inputs before replacing existing normalized output.

### Upgrading to 2.0.4

Upstream first published the 2.0.1 and 2.0.2 registry changes in 2.0.3, including the fix for unspaced date ranges. Release 2.0.4 updates dependencies. The tagged SQL scripts provide a path from 2.0.0 through 2.0.3 to 2.0.4 and a direct path from 2.0.3. A database already on 2.0.1 or 2.0.2 has no outgoing script to reach 2.0.4.

After installing the new files, inspect the paths available on the server:

```sql
SELECT source, target, path
FROM pg_extension_update_paths('edtf_postgres')
WHERE target = '2.0.4' AND source IN ('2.0.0', '2.0.1', '2.0.2', '2.0.3')
ORDER BY source;
```

Run `ALTER EXTENSION edtf_postgres UPDATE TO '2.0.4'` only when a path exists for the installed version. If none exists, retain dependent objects and plan a supported migration before changing the database.
