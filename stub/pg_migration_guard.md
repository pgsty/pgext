## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/README.md)
- [pg_migration_guard.control](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/pg_migration_guard.control)
- [INSTALL.md](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/CHANGELOG.md)
- [pg_migration_guard--0.2.0.sql](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/pg_migration_guard--0.2.0.sql)
- [pg_migration_guard--0.1.0--0.2.0.sql](https://github.com/apjapj/pg_migration_guard/blob/3ce4508f0329fd00d01934cb67411c589cbd39af/pg_migration_guard--0.1.0--0.2.0.sql)

`pg_migration_guard` estimates DDL lock conflicts, table scans and rewrites before a migration. Install the SQL files for PostgreSQL 14 or later and run the example as a superuser. The extension itself needs no preload or restart.

```sql
CREATE EXTENSION pg_migration_guard;
CREATE TABLE migration_example (id bigint PRIMARY KEY);
SELECT * FROM migration_guard(
  'ALTER TABLE migration_example ADD COLUMN note text'
);
```

The function matches one statement against a list of reviewed forms without executing it. An unrecognized form has unknown impact. `migration_guard_conflicts()` shows live conflicts, which can change before deployment. Grant `EXECUTE` on the needed functions and read access to the forms table. Optional `pg_lock_tree` can identify the root blocker. Review any sequence printed by `migration_guard_command()` before use.

### Upgrade to 0.2.0

After installing the new files, upgrade from 0.1.0 with `ALTER EXTENSION pg_migration_guard UPDATE TO '0.2.0'`. The one-argument readers resolve names using the caller’s search path. A deployment pipeline can pass an explicit path to `migration_guard(statement, search_path)`. Review the upgrade warning and run the listed `GRANT` statements. Existing readers need `EXECUTE` on both forms.
