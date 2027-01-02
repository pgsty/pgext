## Usage

Sources:

- [README.md](https://github.com/postgrespro/pg_uprobe/blob/1ba201a52c5ac0d2635e505356ed5ee3a7f7f925/README.md)
- [pg_uprobe--0.3.sql](https://github.com/postgrespro/pg_uprobe/blob/1ba201a52c5ac0d2635e505356ed5ee3a7f7f925/pg_uprobe--0.3.sql)
- [doc/trace_session.md](https://github.com/postgrespro/pg_uprobe/blob/1ba201a52c5ac0d2635e505356ed5ee3a7f7f925/doc/trace_session.md)
- [pg_uprobe.control](https://github.com/postgrespro/pg_uprobe/blob/1ba201a52c5ac0d2635e505356ed5ee3a7f7f925/pg_uprobe.control)
- [v0.3.1](https://github.com/postgrespro/pg_uprobe/releases/tag/v0.3.1)

`pg_uprobe` captures query text, plans, per-node execution, waits and locks, and profiles native functions through Frida Gum. Upstream lists PostgreSQL 15–19, Linux and FreeBSD; ARM64 is not tested.

### Core Workflow

```ini
shared_preload_libraries = 'pg_uprobe'
```

```sql
CREATE EXTENSION pg_uprobe;
SELECT start_session_trace();
SELECT 1;
SELECT stop_session_trace();
```

### Operational Boundaries

Preload the library and restart before creating the extension as a superuser. `start_session_trace()` and `stop_session_trace()` delimit a trace. `set_uprobe()` installs TIME, HIST or MEM probes; `list_uprobes()` and `delete_uprobe()` manage them. Native targets must be exported, non-static, non-inline functions. `pg_uprobe.data_dir` defaults to the server data directory subfolder, and `pg_uprobe.trace_file_limit` limits trace files. Protect those files because they include query text and plans. Tracing adds overhead and is intended for focused investigations.

Distribution 0.3.1 adds PostgreSQL 19 support. The installation script and control file retain SQL version `0.3`.
