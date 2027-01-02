## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/README.md)
- [pg_privilege_drift.control](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/pg_privilege_drift.control)
- [INSTALL.md](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/CHANGELOG.md)
- [pg_privilege_drift--0.2.0.sql](https://github.com/apjapj/pg_privilege_drift/blob/28dc0734ec5e9638addf18e4c51fe868495e5093/pg_privilege_drift--0.2.0.sql)

`pg_privilege_drift` helps administrators review role memberships, grants and row security policies. Install the SQL files for PostgreSQL 14–19 and enable the extension as a superuser in the database under review. No preload or restart is needed.

```sql
CREATE EXTENSION pg_privilege_drift;
SELECT kind, count(*) AS findings
FROM privilege_drift()
GROUP BY kind
ORDER BY kind;
```

Use the full report to review each finding with the object owner. Grant `EXECUTE` only on the functions needed by the review role. `privilege_drift_command()` prints proposed changes without applying them. Check application dependencies and inherited access before changing grants.
