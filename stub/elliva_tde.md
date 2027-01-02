## Usage

Sources:

- [README.md](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/README.md)
- [elliva_tde.control](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/elliva_tde.control)
- [docs/runbook.md](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/docs/runbook.md)
- [elliva_tde--0.9.sql](https://github.com/elliva-tde/tde/blob/278eaad598d4e5f403fbee2beeea3cf9a7132ea4/elliva_tde--0.9.sql)

`elliva_tde` provides encrypted table storage and column types. Release 0.9 is a preview for PostgreSQL 16–18. Install the files for the server version, append `elliva_tde` to `shared_preload_libraries` and restart. As a superuser, check the installation in a disposable database.

```sql
CREATE EXTENSION elliva_tde;
SELECT public.elliva_tde_version();
```

Creating the extension leaves existing tables unchanged. Before using `elliva_heap`, configure the key provider and database key following the upstream runbook. Check the restrictions for your server version and rehearse backup and recovery with the actual key service. Loss of key access can make stored data unreadable.
