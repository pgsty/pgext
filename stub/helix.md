## Usage

Sources:

- [README.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/README.md)
- [helix.control](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/helix.control)
- [helix--0.3.1.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix--0.3.1.sql)
- [helix--0.2.0--0.3.0.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix--0.2.0--0.3.0.sql)
- [helix--0.3.0--0.3.1.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix--0.3.0--0.3.1.sql)
- [helix_post_install_ownership.sql](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/sql/helix_post_install_ownership.sql)
- [setup.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/docs/setup.md)
- [api.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/docs/api.md)
- [CHANGELOG.md](https://github.com/Pg-Helix/pg_helix/blob/3bea5ca700da00c14dfd56da6328b9a7686fdc51/CHANGELOG.md)

`helix` 0.3.1 keeps externally computed labels and embeddings consistent with their source rows. It is a testing release for PostgreSQL 16–18. It supplies capture, leases and publication checks; the application still runs the model worker.

### Install and Set Up Roles

Create the extension as a superuser, then run the supplied ownership script in the same database. `helix_owner` must be NOLOGIN, NOSUPERUSER and NOBYPASSRLS. Give it the documented schema and table privileges; application roles and workers need separate grants.

```sql
CREATE EXTENSION helix;
```

Run the installed `helix_post_install_ownership.sql`, then inspect:

```sql
SELECT * FROM helix_ai.check_install();
SELECT * FROM helix_ai.status;
```

Add application membership to `helix_ai.tenant_member` and scope each worker through `helix_ai.worker_grant`. Setting `helix.tenant` only selects a tenant; it does not grant membership. Do not use NULL wildcard grants as a substitute for a deliberate role model.

### Registration and Worker Loop

`helix_ai.register_source` registers a table with a primary key, model/revision and pipeline. Optional tracked columns restrict both change detection and worker input. It does not enqueue existing rows: call `helix_ai.backfill` until it returns zero. New changes are captured automatically and appear through the generated table view and status view.

The worker calls `helix_ai.claim_job`, `helix_ai.get_job_input` and `helix_ai.publish_result`, each in a separate transaction. Publication checks grants, lease, source digest and generation, model and pipeline. `helix_ai.fail_job` releases a failed lease for retry. Owners can schedule `helix_ai.purge_jobs` for closed jobs. A dimensioned result must be a numeric array of the required length.

### Upgrading to 0.3.1

Pause writes to registered tables. As a superuser, run `ALTER EXTENSION helix UPDATE TO '0.3.1'`, rerun the ownership script, then review `helix_ai.check_install()`. The upgrade can requeue values. It stops on inherited children, tracked virtual generated columns or `reg*` types, and code that the owner cannot safely execute. Keep `helix_owner` free of membership in other roles. A worker must publish with the role that claimed the lease.

Register the partitioned parent. Backfill existing rows after attaching a partition. Each batch continues from the previous key. For rows loaded with triggers disabled, start a new pass with `p_restart => true`. Restore referenced roles before restoring a dump and rerun ownership setup afterward.
