## Usage

Sources:

- [README.md](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/README.md)
- [pg_dml_guard.control](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/pg_dml_guard.control)
- [pg_dml_guard--0.1.1.sql](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/sql/pg_dml_guard--0.1.1.sql)
- [pg_dml_guard--0.1.0--0.1.1.sql](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/sql/pg_dml_guard--0.1.0--0.1.1.sql)
- [LICENSE](https://github.com/lihongjie0209/pg_dml_guard/blob/0.1.1/LICENSE)

`pg_dml_guard` 0.1.1 sets per-statement update and delete row budgets for roles on PostgreSQL 12–19. A statement that exceeds a budget fails with SQLSTATE `54000` and rolls back its changes. Enable the library in the existing preload list, restart, then install as a superuser in each protected database.

### Limit an Application Role

```ini
shared_preload_libraries = 'pg_dml_guard'
```

```sql
CREATE EXTENSION pg_dml_guard;
SELECT dml_guard.set_limits('app_writer', 100, 10);
SELECT * FROM dml_guard.list_limits();
```

### Counting and Maintenance

Use an existing role. Each call to `dml_guard.set_limits()` replaces both budgets. Zero forbids any affected rows and `NULL` leaves that operation unlimited in this rule. `dml_guard.effective_limits()` reports effective limits and `dml_guard.remove_limits()` removes a rule. Normal table permissions still apply. Updates and deletes from synchronous triggers and cascades share the outer statement's budgets.

Installation takes DDL locks while adding triggers to existing local tables. Rules are stored by role OID; use `dml_guard.export_rules()` as a superuser to keep a portable export. The 0.1.1 upstream tests cover TimescaleDB 2.14.2 with PostgreSQL 16.2. The budgets do not limit plain inserts or roll back external side effects.
