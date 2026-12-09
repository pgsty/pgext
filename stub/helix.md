## Usage

Sources:

- [README.md](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/README.md)
- [helix.control](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/helix.control)
- [helix--0.1.0.sql](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/sql/helix--0.1.0.sql)
- [helix_post_install_ownership.sql](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/sql/helix_post_install_ownership.sql)
- [Makefile](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/Makefile)
- [LICENSE](https://github.com/pg-helix/pg_helix/blob/fb47a3273550f45954b64cc736b61a2d385308b9/LICENSE)

Keeps externally computed labels and embeddings consistent with their source rows.

### Enable and Use

```sql
CREATE EXTENSION helix;
```

On PostgreSQL 16–18, create the extension as a superuser and run `helix_post_install_ownership.sql` for the documented restricted `helix_owner` role. Set `helix.tenant` before registering or changing source tables. A separate worker role calls `helix_ai.claim_job`, `helix_ai.get_job_input` and `helix_ai.publish_result` in separate transactions. Publication checks the job lease and source revision.
