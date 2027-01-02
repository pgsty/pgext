## Usage

Sources:

- [README.md](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/README.md)
- [pg_upgrade_ready.control](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/pg_upgrade_ready.control)
- [INSTALL.md](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/INSTALL.md)
- [CHANGELOG.md](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/CHANGELOG.md)
- [pg_upgrade_ready--0.3.0.sql](https://github.com/apjapj/pg_upgrade_ready/blob/5f0c27331f5a55bcacfe837b8674909555f77edd/pg_upgrade_ready--0.3.0.sql)

`pg_upgrade_ready` checks the current database for catalog entries that can block a major upgrade. Install the SQL files on PostgreSQL 14 or later. A superuser can run this example on PostgreSQL 17 before moving to 18. No preload or restart is required.

```sql
CREATE EXTENSION pg_upgrade_ready;
SELECT check_name, object, state
FROM upgrade_ready(18)
WHERE state IN ('blocking', 'review');
```

Choose a target major from 15 through 19 that is newer than the source. Run the report in each database. Review the full output for `not established` checks as well. The extension cannot inspect the target libraries or locales. Run `pg_upgrade --check` against the actual clusters. `upgrade_ready_command(18)` prints suggested changes for review.
