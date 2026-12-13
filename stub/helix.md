## Usage

Sources:

- [README.md](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/README.md)
- [helix.control](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/helix.control)
- [helix--0.2.0.sql](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/sql/helix--0.2.0.sql)
- [helix--0.1.0--0.2.0.sql](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/sql/helix--0.1.0--0.2.0.sql)
- [helix_post_install_ownership.sql](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/sql/helix_post_install_ownership.sql)
- [setup.md](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/docs/setup.md)
- [api.md](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/docs/api.md)
- [CHANGELOG.md](https://github.com/pg-helix/pg_helix/blob/d9d33fba605595a6c24bed85d9133e774b86a286/CHANGELOG.md)

`helix` 0.2.0 keeps externally computed labels and embeddings consistent with their source rows. It is a testing release for PostgreSQL 16–18. It supplies capture, leases and publication checks; the application still runs the model worker.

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

### Upgrade and Boundaries

Stop writes to registered tables, run `ALTER EXTENSION helix UPDATE TO '0.2.0'`, then rerun the ownership script. The upgrade locks registered tables, repairs stored keys/digests and closes superseded jobs. It creates compatibility wildcard tenant and worker grants with warnings; replace these with explicit roles. Regrant permissions on the replaced registration function as needed.

Register a partitioned parent, not each partition. Existing rows in attached partitions need backfill. Truncation and schema changes that would break capture are refused. Logical replication apply that skips triggers is not captured. Backfill repeatedly walks previously queued rows, so size batches deliberately.

Dump and restore as a superuser, restore referenced roles first and rerun ownership setup afterward. Version 0.2.0 includes the extension's registration, value, job and grant data in configuration dumps; inspect installation health after restoring.
