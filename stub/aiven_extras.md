## Usage

Sources:

- [Aiven Extras README for 1.1.22](https://github.com/aiven/aiven-extras/blob/1.1.22/README.md)
- [Control template for 1.1.22](https://github.com/aiven/aiven-extras/blob/1.1.22/aiven_extras.control.in)
- [Build version for 1.1.22](https://github.com/aiven/aiven-extras/blob/1.1.22/Makefile)
- [Installation SQL and default privileges](https://github.com/aiven/aiven-extras/blob/1.1.22/sql/aiven_extras.sql)

`aiven_extras` is an Aiven-maintained collection of narrowly scoped wrappers for operations that normally require elevated PostgreSQL privileges. After a privileged operator installs it, eligible non-superusers can administer selected logical-replication objects, configure session-local `auto_explain`, adjust selected pgaudit settings, and run controlled dblink operations. It installs into the fixed `aiven_extras` schema and does not grant general superuser access.

### Logical Replication Workflow

Installation requires the server-side `dblink` library. Use a role with `REPLICATION` for the replication connection to the publisher. Qualify table names with their schemas and restrict wrapper grants to the roles that need them.

```sql
CREATE EXTENSION aiven_extras;

SELECT aiven_extras.pg_create_publication(
  'pub1', 'INSERT,UPDATE', 'public.foo', 'public.bar'
);

SELECT * FROM aiven_extras.pg_list_all_subscriptions();
```

The replication surface includes `pg_create_publication`, `pg_create_publication_for_all_tables`, `pg_create_subscription`, `pg_drop_subscription`, `pg_alter_subscription_enable`, `pg_alter_subscription_disable`, `pg_alter_subscription_refresh_publication`, `pg_list_all_subscriptions`, and `pg_stat_replication_list`. Subscription creation still performs network and replication-slot work; it is not made transactional by the wrapper.

### Session Diagnostics

`auto_explain_load` loads `auto_explain` for the current session. The `set_auto_explain_*` family then changes that session's settings only.

```sql
SELECT aiven_extras.auto_explain_load();
SELECT aiven_extras.set_auto_explain_log_min_duration('2000');
SELECT aiven_extras.set_auto_explain_log_analyze('on');
```

Other exposed helpers include `claim_public_schema_ownership`, `dblink_record_execute`, `dblink_slot_create_or_drop`, `explain_statement`, `session_replication_role`, `set_pgaudit_parameter`, and `set_pgaudit_role_parameter`.

### Operational Notes

- On a fresh install of `1.1.22` on PostgreSQL 15–18, `PUBLIC` has schema `USAGE` but cannot execute any `SECURITY DEFINER` function, including `auto_explain_load` and `pg_list_all_subscriptions`. Grant execution per function as needed.
- On PostgreSQL 15 this restriction also covers the wrappers for creating, enabling and disabling subscriptions. On PostgreSQL 16–18 those three wrappers are executable by default and run as `SECURITY INVOKER`, so the caller needs the underlying privileges. Prefer native `CREATE SUBSCRIPTION`.
- Subscription connection strings can contain credentials. Keep them out of logs, query history, and error-reporting pipelines, and prefer provider-supported secret handling.
- Enabling plan analysis can add execution overhead and expose query text or values in logs. Use `auto_explain` selectively, especially with analysis enabled.
